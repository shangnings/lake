"""
缠论服务数据模型
"""
from pydantic import BaseModel, Field
from typing import Any, Dict, Optional


class KLineItem(BaseModel):
    """K 线数据"""
    date: str
    date_ms: int
    open: float
    high: float
    low: float
    close: float
    volume: int
    turnover: Optional[float] = None


class BiItem(BaseModel):
    """笔"""
    idx: int
    start_idx: int
    end_idx: int
    start_price: float
    end_price: float
    dir: str  # "up" or "down"
    is_sure: bool


class ZhongshuItem(BaseModel):
    """中枢"""
    idx: int
    high: float
    low: float
    start_idx: int
    end_idx: int
    bi_count: int


class BSPItem(BaseModel):
    """买卖点"""
    idx: int
    type: str
    is_buy: bool
    price: float
    date: str
    is_sure: bool


class ChanAnalysisResponse(BaseModel):
    """缠论分析响应"""
    stock_code: str
    period: str = "day"
    klines: list[KLineItem] = []
    bi_list: list[BiItem] = []
    zhongshu_list: list[ZhongshuItem] = []
    bsp_list: list[BSPItem] = []


class AnalyzeRequest(BaseModel):
    """分析请求参数"""
    stock_code: str = Field(..., description="股票代码，如 '600519' 或 '600519.SH'")
    days: int = Field(default=250, ge=1, le=1000, description="分析天数")
    adjust: str = Field(default="forward", description="复权类型")


class BacktestRequest(BaseModel):
    """Python 策略回测请求。"""

    stock_code: str = Field(..., description="股票代码")
    stock_name: str = Field(default="", description="股票名称")
    days: int = Field(default=250, ge=30, le=2000, description="获取 K 线数量")
    hold_days: int = Field(default=5, ge=1, le=60, description="持有天数")
    strategy_name: str = Field(default="golden_needle", description="策略编码")
    strategy_config: Dict[str, Any] = Field(default_factory=dict, description="策略参数")
