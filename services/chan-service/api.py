"""
缠论分析服务 API — FastAPI 入口
"""
import os
import sys
import time
import traceback
from contextlib import asynccontextmanager
from typing import List, Optional

from fastapi import FastAPI, Query, HTTPException
from fastapi.middleware.cors import CORSMiddleware

from config import ChanServiceConfig
from models import (
    AnalyzeRequest,
    BacktestRequest,
    BSPItem,
    ChanAnalysisResponse,
    KLineItem,
    ZhongshuItem,
    BiItem,
)
from kline_provider import KLineProvider, StockInfo, SectorInfo
from trading.backtest_service import BacktestService
from trading.screening import DBStocksDetector
from trading.strategies import list_strategies


def _normalize_thscode(stock_code: str) -> str:
    """规范化股票代码为同花顺格式"""
    code = stock_code.strip()
    if "." in code:
        return code
    if code.startswith("6"):
        return f"{code}.SH"
    elif code.startswith("0") or code.startswith("3") or code.startswith("2"):
        return f"{code}.SZ"
    elif code.startswith("8") or code.startswith("4"):
        return f"{code}.BJ"
    return f"{code}.SH"


def _build_db_url(config: ChanServiceConfig) -> dict:
    """构建数据库连接配置"""
    return {
        "host": config.db_host,
        "port": config.db_port,
        "user": config.db_user,
        "password": config.db_password,
        "dbname": config.db_name,
    }


# 全局配置
config = ChanServiceConfig()

# 创建提供者（从数据库读取数据源配置）
provider = KLineProvider(
    db_url=_build_db_url(config),
    fallback_ratio=0.8,
)

# 创建缠论引擎
from chan_engine import ChanEngine
engine = ChanEngine()
backtest_service = BacktestService(provider)


@asynccontextmanager
async def lifespan(app: FastAPI):
    """应用生命周期管理"""
    print(f"[ChanService] Starting on {config.host}:{config.port}", flush=True)
    print(f"[ChanService] DB: {config.db_host}:{config.db_port}/{config.db_name}", flush=True)
    print(f"[ChanService] Fuyao API key: {'*' * 8 if config.api_key else '(empty)'}", flush=True)
    print(f"[ChanService] DB fallback ratio: {config.db_fallback_ratio}", flush=True)
    # 打印加载的数据源
    print(f"[ChanService] Providers loaded: {[pc.name for pc in provider._provider_configs]}", flush=True)
    yield
    print("[ChanService] Stopping", flush=True)


app = FastAPI(
    title="Chan Analysis Service",
    description="缠论分析服务 — 基于 chanpy_lib",
    version="1.0.0",
    lifespan=lifespan,
)

# CORS
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


@app.get("/health")
async def health_check():
    """健康检查"""
    return {"status": "ok", "service": "chan-analysis", "timestamp": time.time()}


# ==================== 缠论分析 ====================

@app.get("/api/chan/analyze")
async def analyze(
    stock_code: str = Query(..., description="股票代码，如 '600519' 或 '600519.SH'"),
    days: int = Query(default=250, ge=1, le=1000, description="分析天数"),
    adjust: str = Query(default="forward", description="复权类型：forward/none/backward"),
):
    """
    缠论分析接口

    数据获取策略：
    1. 优先从 MySQL stock_k_line 表获取 K 线数据
    2. 数据库数据不足时，按 provider 配置依次尝试网络数据源
    3. 所有数据源都失败时，返回明确的数据源错误信息
    """
    start_time = time.time()

    try:
        thscode = _normalize_thscode(stock_code)

        # 1. 获取 K 线数据（数据库优先，不足时依次尝试各数据源）
        klines = provider.get_klines(stock_code, days, adjust)

        if not klines:
            # 所有数据源都不可用，列出每个数据源的状态
            errors = []
            for pc in provider._provider_configs:
                errors.append(f"{pc.label}({pc.name}): disabled" if not pc.is_active else f"{pc.label}({pc.name}): unavailable")

            error_msg = f"No K-line data found for stock: {stock_code}. "
            error_msg += "Database has no K-line records for this stock. "
            error_msg += "Network data source attempts: " + "; ".join(errors) if errors else "No network data sources configured."
            raise HTTPException(status_code=404, detail=error_msg)

        # 2. 执行缠论计算（需要至少几根K线）
        if len(klines) < 5:
            raise HTTPException(
                status_code=400,
                detail=f"Insufficient K-line data for stock: {stock_code}. Got {len(klines)} klines, need at least 5.",
            )

        result = engine.analyze(thscode, klines)

        # 3. 规范化 date_ms 为毫秒格式（chanpy 返回的是秒，需要转毫秒）
        for k in result["klines"]:
            if k["date_ms"] > 0 and k["date_ms"] < 1e12:
                k["date_ms"] *= 1000

        elapsed = time.time() - start_time
        kline_count = len(result["klines"])
        bi_count = len(result["bi_list"])
        zs_count = len(result["zhongshu_list"])
        bsp_count = len(result["bsp_list"])
        print(f"[ChanService] Analysis complete: {stock_code} -> {kline_count} klines, "
              f"{bi_count} bi, {zs_count} zs, {bsp_count} bsp in {elapsed:.2f}s", flush=True)

        return result

    except HTTPException:
        raise
    except Exception as e:
        print(f"[ChanService] Error analyzing {stock_code}: {e}", flush=True)
        traceback.print_exc()
        raise HTTPException(
            status_code=500,
            detail=f"Chan analysis failed: {str(e)}",
        )


# ==================== 行情 API ====================

@app.get("/api/kline/{stock_code}")
def get_kline(
    stock_code: str,
    days: int = Query(default=250, ge=1, le=1000, description="K 线数量"),
    adjust: str = Query(default="forward", description="复权类型"),
):
    """返回统一的日线数据，数据库不足时自动按配置回退到网络数据源。"""
    thscode = _normalize_thscode(stock_code)
    klines = provider.get_klines(stock_code, days, adjust)
    if not klines:
        raise HTTPException(status_code=404, detail=f"No K-line data found for stock: {stock_code}")
    return {
        "stock_code": thscode,
        "period": "day",
        "klines": klines,
    }


@app.get("/api/kline/akshare/{stock_code}")
def get_akshare_kline(
    stock_code: str,
    days: int = Query(default=60, ge=1, le=1000, description="K 线数量"),
):
    """仅通过 AKShare 获取日线，保留原 Go Provider 所需的数组格式。"""
    from trading.akshare_kline import fetch_kline

    rows = fetch_kline(stock_code, days)
    if rows and isinstance(rows[0], dict) and rows[0].get("error"):
        raise HTTPException(status_code=502, detail=str(rows[0]["error"]))
    return rows


# ==================== 策略筛选与回测 ====================

@app.get("/api/screening/strategies")
def get_screening_strategies():
    """列出 Python 服务支持的筛选策略。"""
    return {"strategies": list_strategies()}


@app.post("/api/screening/tasks/{task_id}/run")
def run_screening_task(task_id: int):
    """执行 task 表中由 Python 负责的形态筛选任务。"""
    detector = DBStocksDetector(
        db_config={
            "host": config.db_host,
            "port": config.db_port,
            "user": config.db_user,
            "password": config.db_password,
            "database": config.db_name,
            "charset": "utf8mb4",
        },
        kline_provider=provider,
    )
    result_count = detector.run_task(task_id)
    if result_count < 0:
        raise HTTPException(status_code=500, detail=f"Screening task {task_id} failed")
    return {
        "status": "success",
        "task_id": task_id,
        "result_count": result_count,
    }


@app.post("/api/backtest/run")
def run_backtest(payload: BacktestRequest):
    """使用统一行情服务运行 Python 策略回测。"""
    try:
        return backtest_service.run(
            stock_code=payload.stock_code,
            stock_name=payload.stock_name,
            days=payload.days,
            hold_days=payload.hold_days,
            strategy_name=payload.strategy_name,
            strategy_config=payload.strategy_config,
        )
    except ValueError as exc:
        raise HTTPException(status_code=400, detail=str(exc))
    except Exception as exc:
        traceback.print_exc()
        raise HTTPException(status_code=500, detail=f"Backtest failed: {exc}")


# ==================== 股票查询 ====================

@app.get("/api/stocks")
async def list_stocks(
    keyword: str = Query(default="", description="关键词搜索（股票名称或代码）"),
    sector_id: Optional[int] = Query(default=None, description="板块ID（None 表示全部）"),
    page: int = Query(default=1, ge=1, description="页码"),
    size: int = Query(default=20, ge=1, le=200, description="每页数量"),
):
    """股票列表接口（分页 + 关键词搜索）"""
    stocks, total = provider.get_stocks_by_sector(sector_id, keyword, page, size)

    return {
        "total": total,
        "page": page,
        "size": size,
        "stocks": [
            {"code": s.code, "name": s.name, "sector_id": s.sector_id}
            for s in stocks
        ],
    }


@app.get("/api/stocks/{stock_code}")
async def get_stock(stock_code: str):
    """单只股票详情接口"""
    info = provider.get_stock_info(stock_code)
    if info is None:
        raise HTTPException(
            status_code=404,
            detail=f"Stock not found: {stock_code}",
        )

    return {
        "code": info.code,
        "name": info.name,
        "sector_id": info.sector_id,
    }


# ==================== 板块查询 ====================

@app.get("/api/sectors")
async def list_sectors():
    """板块列表接口"""
    sectors = provider.get_all_sectors()

    return {
        "sectors": [
            {"id": s.id, "name": s.name, "code": s.code}
            for s in sectors
        ],
    }


@app.get("/api/sectors/{sector_id}/stocks")
async def list_sector_stocks(
    sector_id: int,
    keyword: str = Query(default="", description="关键词搜索"),
    page: int = Query(default=1, ge=1, description="页码"),
    size: int = Query(default=20, ge=1, le=200, description="每页数量"),
):
    """板块下的股票列表（分页 + 关键词搜索）"""
    stocks, total = provider.get_stocks_by_sector(sector_id, keyword, page, size)

    return {
        "total": total,
        "page": page,
        "size": size,
        "stocks": [
            {"code": s.code, "name": s.name, "sector_id": s.sector_id}
            for s in stocks
        ],
    }


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(
        "main:app",
        host=config.host,
        port=config.port,
        reload=False,
        log_level="info",
    )
