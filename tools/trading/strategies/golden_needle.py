from .base import BaseStrategy
from typing import Dict, Any, Optional, List
import pandas as pd
import numpy as np


class GoldenNeedleStrategy(BaseStrategy):
    """金针探底策略

    检测标准：
    1. 下影线长度 / 实体长度 >= 0.8（默认 0.8，可配置）
    2. 实体很小，占 K 线比例 <= 20%
    3. 成交量放大（可选）
    4. 当前最低价创 N 日新低（默认 9 日）
    """

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        super().__init__(config)
        self.min_shadow_to_body_ratio = self.config.get("min_shadow_to_body_ratio", 0.8)
        self.max_body_ratio = self.config.get("max_body_ratio", 0.2)
        self.volume_ratio = self.config.get("volume_ratio", 1.5)
        self.volume_ma_days = self.config.get("volume_ma_days", 5)
        self.lookback_days = self.config.get("lookback_days", 9)

    def get_name(self) -> str:
        return "golden_needle"

    def get_description(self) -> str:
        return "检测金针探底形态（下影线/实体>=0.8 + 小实体 + 创新低）"

    def get_required_count(self) -> int:
        return max(self.volume_ma_days + self.lookback_days + 10, 20)

    def validate_config(self) -> bool:
        if (
            not isinstance(self.min_shadow_to_body_ratio, (int, float))
            or self.min_shadow_to_body_ratio <= 0
        ):
            print(f"[WARN] min_shadow_to_body_ratio 配置无效，使用默认值 0.8")
            self.min_shadow_to_body_ratio = 0.8

        if (
            not isinstance(self.max_body_ratio, (int, float))
            or self.max_body_ratio <= 0
            or self.max_body_ratio > 1
        ):
            print(f"[WARN] max_body_ratio 配置无效，使用默认值 0.2")
            self.max_body_ratio = 0.2

        if not isinstance(self.volume_ratio, (int, float)) or self.volume_ratio <= 0:
            print(f"[WARN] volume_ratio 配置无效，使用默认值 1.5")
            self.volume_ratio = 1.5

        if not isinstance(self.volume_ma_days, int) or self.volume_ma_days < 1:
            print(f"[WARN] volume_ma_days 配置无效，使用默认值 5")
            self.volume_ma_days = 5

        if not isinstance(self.lookback_days, int) or self.lookback_days < 1:
            print(f"[WARN] lookback_days 配置无效，使用默认值 9")
            self.lookback_days = 9

        return True

    def check(
        self, stock_code: str, stock_name: str = None, df: Optional[pd.DataFrame] = None
    ) -> List[Dict[str, Any]]:
        
        if df is None or len(df) < self.get_required_count():
            return []

        results = []

        for i in range(self.lookback_days, len(df)):
            row = df.iloc[i]

            if (
                self._is_golden_needle(row)
                and self._is_new_low(df, i)
                and self._is_volume_enlarged(df, i)
            ):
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
                    }
                )

        return results

    def _is_golden_needle(self, row) -> bool:
        """判断是否为金针探底形态"""
        low = row["low"]
        open_price = row["open"]
        close = row["close"]

        body_height = abs(close - open_price)
        if body_height < 1e-6:
            return False

        body_bottom = min(open_price, close)
        lower_shadow = body_bottom - low

        shadow_to_body_ratio = lower_shadow / body_height
        body_ratio = body_height / (row["high"] - low)

        is_long_shadow = shadow_to_body_ratio >= self.min_shadow_to_body_ratio
        is_small_body = body_ratio <= self.max_body_ratio

        return is_long_shadow and is_small_body

    def _is_new_low(self, df: pd.DataFrame, index: int) -> bool:
        """判断当前最低价是否为 N 日新低"""
        current_low = df.iloc[index]["low"]

        start_idx = index - self.lookback_days
        prev_lows = df.iloc[start_idx:index]["low"]

        max_prev_low = prev_lows.max()

        return current_low < max_prev_low

    def _is_volume_enlarged(self, df: pd.DataFrame, index: int) -> bool:
        """判断是否放量"""
        current_volume = df.iloc[index]["volume"]

        start_idx = index - self.volume_ma_days
        prev_volumes = df.iloc[start_idx:index]["volume"]

        avg_volume = prev_volumes.mean()

        if avg_volume < 1e-6:
            return False

        return current_volume >= avg_volume * self.volume_ratio
