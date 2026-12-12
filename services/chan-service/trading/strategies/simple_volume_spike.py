from .base import BaseStrategy
from typing import Dict, Any, Optional, List
import pandas as pd


class SimpleVolumeSpikeStrategy(BaseStrategy):
    """简单放量检测策略

    检测标准：
    成交量放大倍数 >= 实体比例 * volume_ratio
    阈值默认 1.2 倍
    """

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        super().__init__(config)
        self.volume_ratio = self.config.get("volume_ratio", 1.2)

    def get_name(self) -> str:
        return "simple_volume_spike"

    def get_description(self) -> str:
        return "成交量放大倍数与实体比例比较是否放量"

    def get_required_count(self) -> int:
        """需要至少 2 根 K 线"""
        return 2

    def validate_config(self) -> bool:
        if not isinstance(self.volume_ratio, (int, float)) or self.volume_ratio <= 0:
            print(f"[WARN] volume_ratio 配置无效，使用默认值 1.2")
            self.volume_ratio = 1.2

        return True

    def check(
        self, stock_code: str, stock_name: str = None, df: Optional[pd.DataFrame] = None
    ) -> List[Dict[str, Any]]:
        """检查最新周期是否放量（只检测最新周期与前一周期）

        Args:
            stock_code: 股票代码
            stock_name: 股票名称（可选）
            df: K 线数据（可选，提供则直接使用，否则自动获取）

        Returns:
            list: 符合条件的结果列表
        """

        if df is None or len(df) < self.get_required_count():
            return []

        results = []
        i = len(df) - 1
        row = df.iloc[i]

        if self._is_volume_enlarged(df, i):
            results.append(
                {
                    "code": stock_code,
                    "name": stock_name,
                    "strategy": self.get_name(),
                    "date": str(row.get("trade_date", "")),
                    "open": float(row["open"]),
                    "close": float(row["close"]),
                    "high": float(row["high"]),
                    "low": float(row["low"]),
                    "volume": int(row["volume"]),
                    "volume_ratio": self._calculate_volume_ratio(df, i),
                    "body_ratio": self._calculate_body_ratio(df, i),
                    "spike_ratio": self._calculate_spike_ratio(df, i),
                }
            )

        return results

    def _is_volume_enlarged(self, df: pd.DataFrame, index: int) -> bool:
        """判断是否放量

        条件：
        成交量放大倍数 >= 实体比例 * volume_ratio
        """
        current_volume = df.iloc[index]["volume"]
        prev_volume = df.iloc[index - 1]["volume"]

        if prev_volume < 1e-6:
            return False

        row = df.iloc[index]
        kline_height = row["high"] - row["low"]
        if kline_height < 1e-6:
            return False

        body_height = abs(row["close"] - row["open"])
        body_ratio = body_height / kline_height

        volume_ratio = current_volume / prev_volume

        return volume_ratio >= body_ratio * self.volume_ratio

    def _calculate_volume_ratio(self, df: pd.DataFrame, index: int) -> float:
        """计算成交量比（当前成交量 / 前一周期成交量）"""
        current_volume = df.iloc[index]["volume"]
        prev_volume = df.iloc[index - 1]["volume"]

        if prev_volume < 1e-6:
            return 0.0

        return round(current_volume / prev_volume, 2)

    def _calculate_body_ratio(self, df: pd.DataFrame, index: int) -> float:
        """计算实体比例"""
        row = df.iloc[index]
        kline_height = row["high"] - row["low"]
        if kline_height < 1e-6:
            return 0.0

        body_height = abs(row["close"] - row["open"])
        return round(body_height / kline_height, 4)

    def _calculate_spike_ratio(self, df: pd.DataFrame, index: int) -> float:
        """计算放量比例 (volume_ratio / body_ratio)"""
        volume_ratio = self._calculate_volume_ratio(df, index)
        body_ratio = self._calculate_body_ratio(df, index)

        if body_ratio < 1e-6:
            return 0.0

        return round(volume_ratio / body_ratio, 2)
