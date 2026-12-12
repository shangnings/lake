from abc import ABC, abstractmethod
from typing import Dict, Any, Optional, TYPE_CHECKING, List
import pandas as pd

if TYPE_CHECKING:
    from tickflow import TickFlow


class BaseStrategy(ABC):
    """K 线形态检测策略基类"""

    def __init__(
        self, config: Optional[Dict[str, Any]] = None, tf: Optional["TickFlow"] = None
    ):
        self.config = config or {}
        self.kline_level = self.config.get("kline_level", "daily")

    @abstractmethod
    def get_required_count(self) -> int:
        """获取需要的 K 线数量"""
        pass

    @abstractmethod
    def check(
        self, stock_code: str, stock_name: str = None, df: Optional[pd.DataFrame] = None
    ) -> List[Dict[str, Any]]:
        """检查 K 线是否符合策略条件

        Args:
            stock_code: 股票代码
            stock_name: 股票名称（可选）
            df: K 线数据（可选，提供则直接使用，否则自动获取）

        Returns:
            list: 符合条件的结果列表
        """
        pass

    @abstractmethod
    def get_name(self) -> str:
        """获取策略名称"""
        pass

    @abstractmethod
    def get_description(self) -> str:
        """获取策略描述"""
        pass

    def validate_config(self) -> bool:
        """验证配置是否有效"""
        return True

    def preprocess_data(self, df: pd.DataFrame) -> pd.DataFrame:
        """预处理 K 线数据，确保日期列存在"""
        if df is None or df.empty:
            return df

        if "trade_date" in df.columns:
            df["date"] = df["trade_date"]
        elif isinstance(df.index, pd.DatetimeIndex):
            df["date"] = df.index.strftime("%Y-%m-%d")
        else:
            df["date"] = df.index.astype(str)

        return df
