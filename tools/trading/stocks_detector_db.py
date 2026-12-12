"""
K 线形态检测工具 - 数据库版

从 task 表读取任务配置 → 从 strategy 表读取策略配置 → 执行检测
→ 写入 task_result 表 → 更新 task 状态
"""

import sys
import os
import json
import time
import logging
from datetime import datetime
from typing import Dict, List, Optional, Any

import pymysql
from pymysql.cursors import DictCursor

script_dir = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, script_dir)
os.chdir(script_dir)

from strategies import get_strategy
from utils import setup_logger, validate_stock_code


DB_CONFIG = {
    "host": os.getenv("DB_HOST", "localhost"),
    "port": int(os.getenv("DB_PORT", "3306")),
    "user": os.getenv("DB_USER", "root"),
    "password": os.getenv("DB_PASSWORD", "change-me"),
    "database": os.getenv("DB_NAME", "stock_system"),
    "charset": "utf8mb4",
}


def parse_number(val: Any) -> Optional[float]:
    if val is None:
        return None
    try:
        return round(float(val), 4)
    except (ValueError, TypeError):
        return None


def extract_score(strategy_name: str, fields: dict) -> float:
    if strategy_name == "simple_volume_spike":
        return fields.get("spike_ratio", 0) or 0
    if strategy_name == "shadow_line":
        return fields.get("shadow_ratio", 0) or 0
    if strategy_name == "golden_needle":
        return fields.get("shadow_to_body_ratio", 0) or 0
    if strategy_name == "macd_divergence":
        return fields.get("divergence_strength", 0) or 0
    return 0


class DBStocksDetector:
    """基于数据库的 K 线形态检测工具"""

    def __init__(self, db_config: Optional[Dict] = None):
        self.db_config = db_config or DB_CONFIG
        self.logger = setup_logger("DBDetector", level=logging.INFO)
        self._data_cache: Dict[str, Any] = {}

    def _get_connection(self):
        return pymysql.connect(**self.db_config)

    def run_task(self, task_id: int) -> int:
        """执行指定 task 的检测逻辑

        流程：
        1. 读取 task 记录 → 获取 kline_level、stock_scope、exchange_filter、target_stocks
        2. 从 strategy 表读取启用的策略配置 → 初始化策略
        3. 获取股票列表（DB 或 target_stocks）
        4. 执行检测
        5. 写入 task_result
        6. 更新 task 状态
        """
        conn = self._get_connection()
        task = None
        try:
            with conn.cursor(DictCursor) as cursor:
                cursor.execute("SELECT * FROM task WHERE id = %s", (task_id,))
                task = cursor.fetchone()
        finally:
            conn.close()

        if not task:
            self.logger.error(f"Task {task_id} 不存在")
            return -1

        self.logger.info(f"执行检测：{task['name']} (id={task_id})")

        self._update_task(task_id, status="running")
        start_time = time.time()

        try:
            # 从 strategy 表读取启用的策略
            strategies = self._build_strategies()
            if not strategies:
                raise ValueError("strategy 表无启用的策略，请先运行 seed_strategies_db.py")

            # 获取股票列表
            stock_list = self._get_stock_list(task)
            if not stock_list:
                raise ValueError("股票列表为空")

            kline_level = task.get("kline_level", "day")

            self.logger.info(f"  K 线：{kline_level}")
            self.logger.info(f"  策略：{len(strategies)} 个")
            self.logger.info(f"  标的：{len(stock_list)} 只")

            all_results: List[Dict] = []

            for i, stock_code in enumerate(stock_list, 1):
                self.logger.info(f"  [{i}/{len(stock_list)}] {stock_code}...")

                max_count = max(s.get_required_count() for s in strategies)
                df = self._get_kline(stock_code, kline_level, max_count)

                if df is None or df.empty:
                    continue

                # 只检测最新周期，每个股票每个策略最多一条结果
                latest_trade_date = str(df['trade_date'].iloc[-1]) if 'trade_date' in df.columns else None

                for strategy in strategies:
                    results = strategy.check(stock_code, stock_list.get(stock_code, "未知"), df)
                    if latest_trade_date:
                        results = [r for r in results if str(r.get('date', '')) == latest_trade_date]
                    all_results.extend(results)

            inserted = self._save_results(task_id, all_results)
            elapsed = time.time() - start_time

            self._update_task(task_id, status="success", duration=int(elapsed), result_count=inserted)
            self.logger.info(f"  完成：{inserted} 条结果，耗时 {elapsed:.1f} 秒")
            return inserted

        except Exception as e:
            elapsed = time.time() - start_time
            self._update_task(task_id, status="failed", duration=int(elapsed), error=str(e))
            self.logger.error(f"  失败：{e}")
            return -1

    def _build_strategies(self) -> list:
        """从 strategy 表读取启用的策略配置

        strategy.config_json 格式：
          { "config": {"min_shadow_ratio": 0.5, ...}, "schema": {...} }

        Returns:
            list: BaseStrategy 实例列表
        """
        conn = self._get_connection()
        try:
            with conn.cursor(DictCursor) as cursor:
                cursor.execute(
                    "SELECT code, config_json FROM strategy WHERE is_active = 1 ORDER BY id ASC"
                )
                rows = cursor.fetchall()
        finally:
            conn.close()

        if not rows:
            return []

        strategies = []
        for row in rows:
            code = row["code"]
            raw = row["config_json"]
            if not raw:
                self.logger.warning(f"  策略 {code} 无配置，跳过")
                continue

            try:
                parsed = json.loads(raw) if isinstance(raw, str) else raw
                # config_json 格式为 {"config": {...}, "schema": {...}}
                cfg = parsed.get("config", parsed) if isinstance(parsed, dict) else {}
            except json.JSONDecodeError:
                self.logger.warning(f"  策略 {code} 配置 JSON 解析失败，跳过")
                continue

            try:
                s = get_strategy(code, cfg)
                if s.validate_config():
                    strategies.append(s)
                    self.logger.info(f"    策略：{s.get_name()} - {s.get_description()}")
            except ValueError as e:
                self.logger.warning(f"    {e}")

        return strategies

    def _get_stock_list(self, task: Dict) -> Dict[str, str]:
        """从 database 或 target_stocks 获取股票列表

        Returns:
            dict: {stock_code: stock_name}
        """
        scope = task.get("stock_scope", "targets")
        exchange_filter_str = task.get("exchange_filter", "")

        conn = self._get_connection()
        try:
            if scope == "all":
                with conn.cursor(DictCursor) as cursor:
                    cursor.execute("SELECT full_code, name FROM stock WHERE status = 'active'")
                    rows = cursor.fetchall()
            else:
                raw_stocks = task.get("target_stocks", "[]")
                if isinstance(raw_stocks, str):
                    codes = json.loads(raw_stocks) if raw_stocks else []
                else:
                    codes = raw_stocks or []

                if not codes:
                    return {}

                placeholders = ",".join(["%s"] * len(codes))
                with conn.cursor(DictCursor) as cursor:
                    cursor.execute(
                        f"SELECT full_code, name FROM stock WHERE full_code IN ({placeholders})",
                        codes,
                    )
                    rows = cursor.fetchall()

            stocks = {r["full_code"]: r["name"] for r in rows if r["full_code"]}
        finally:
            conn.close()

        if exchange_filter_str:
            filters = [e.strip() for e in exchange_filter_str.split(",") if e.strip()]
            if filters:
                stocks = {
                    code: name for code, name in stocks.items()
                    if any(code.endswith(f".{e}") for e in filters)
                }

        return stocks

    def _get_kline(self, stock_code: str, kline_level: str, count: int) -> Any:
        """获取 K 线数据（带缓存）"""
        from provider import get_provider

        cache_key = f"{stock_code}_{kline_level}_{count}"
        if cache_key in self._data_cache:
            return self._data_cache[cache_key]

        if not validate_stock_code(stock_code):
            return None

        # 从 provider 表读取活跃的数据源
        provider_name, provider_config = self._get_active_provider()
        if not provider_name:
            self.logger.error("  provider 表中无活跃数据源，跳过")
            return None
        from provider import get_provider
        try:
            provider = get_provider(provider_name, provider_config)
            df = provider.get_kline_history(symbol=stock_code, period=kline_level, count=count)
            if df is not None and not df.empty:
                self._data_cache[cache_key] = df
            return df
        except Exception as e:
            self.logger.error(f"  获取 {stock_code} 数据失败：{e}")
            return None

    def _get_active_provider(self) -> tuple:
        """从 provider 表读取活跃的数据源配置

        Returns:
            tuple: (provider_name, provider_config_dict) 若无活跃数据源则返回 (None, None)
        """
        conn = self._get_connection()
        try:
            with conn.cursor(DictCursor) as cursor:
                cursor.execute("SELECT name, config FROM provider WHERE is_active = 1 LIMIT 1")
                row = cursor.fetchone()
        finally:
            conn.close()

        if not row:
            return None, None

        name = row["name"]
        config_raw = row["config"]
        config = {}
        if config_raw:
            try:
                config = json.loads(config_raw) if isinstance(config_raw, str) else config_raw
            except json.JSONDecodeError:
                self.logger.warning(f"  provider {name} 配置 JSON 解析失败")
        return name, config

    def _save_results(self, task_id: int, results: List[Dict]) -> int:
        conn = self._get_connection()
        try:
            with conn.cursor() as cursor:
                cursor.execute("UPDATE task_result SET deleted_at = NOW() WHERE task_id = %s AND deleted_at IS NULL", (task_id,))
            conn.commit()

            if not results:
                return 0

            rows = []
            for r in results:
                code = r.get("code", "")
                name = r.get("name", "")
                strategy_name = r.get("strategy", "")
                date_str = str(r.get("date", ""))

                base_keys = {"code", "name", "strategy", "date"}
                metrics = {k: v for k, v in r.items() if k not in base_keys}
                calc_json = json.dumps(metrics, ensure_ascii=False)

                # 分离 full_code 中的交易所后缀
                parts = code.rsplit(".", 1)
                stock_code_only = parts[0] if len(parts) > 1 else code
                full_code = code if len(parts) > 1 else ""

                rows.append((
                    task_id,
                    stock_code_only,
                    full_code,
                    name,
                    strategy_name,
                    calc_json,
                    parse_number(extract_score(strategy_name, metrics)),
                    date_str if date_str else datetime.now().strftime("%Y-%m-%d %H:%M:%S"),
                ))

            sql = (
                "INSERT INTO task_result "
                "(task_id, stock_code, full_code, stock_name, strategy_name, "
                " calculation_result, score, match_time) "
                "VALUES (%s, %s, %s, %s, %s, %s, %s, %s)"
            )
            with conn.cursor() as cursor:
                cursor.executemany(sql, rows)
            conn.commit()
            return len(rows)
        finally:
            conn.close()

    def _update_task(self, task_id: int, status: str, duration: int = 0, result_count: int = 0, error: str = ""):
        conn = self._get_connection()
        try:
            with conn.cursor() as cursor:
                if status == "running":
                    cursor.execute(
                        "UPDATE task SET status = %s, retry_count = retry_count + 1 WHERE id = %s",
                        (status, task_id),
                    )
                elif status in ("success", "failed"):
                    cursor.execute(
                        "UPDATE task SET status = %s, duration_seconds = %s, "
                        "result_count = %s, last_executed_at = NOW(), "
                        "error_message = %s WHERE id = %s",
                        (status, duration, result_count, error, task_id),
                    )
            conn.commit()
        finally:
            conn.close()


def main():
    import argparse

    parser = argparse.ArgumentParser(description="K 线形态检测工具（数据库版）")
    parser.add_argument("--task", type=int, required=True, help="task 表 ID")
    args = parser.parse_args()

    detector = DBStocksDetector()
    start = time.time()
    count = detector.run_task(args.task)
    if count >= 0:
        print(f"耗时：{time.time() - start:.1f} 秒，{count} 条结果")


if __name__ == "__main__":
    main()
