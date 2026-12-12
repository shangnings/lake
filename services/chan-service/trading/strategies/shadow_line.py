from .base import BaseStrategy
from typing import Dict, Any, Optional, List
import pandas as pd


class ShadowLineStrategy(BaseStrategy):
    """长下影线策略

    检测标准：
    1. 下影线占 K 线总高度的比例 >= min_shadow_ratio
    2. 上影线占 K 线总高度的比例 <= max_upper_shadow_ratio
    3. 实体占 K 线总高度的比例 <= max_body_ratio（实体不能太大）
    """

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        super().__init__(config)
        self.min_shadow_ratio = self.config.get("min_shadow_ratio", 0.5)
        self.max_upper_shadow_ratio = self.config.get("max_upper_shadow_ratio", 0.3)
        self.max_body_ratio = self.config.get("max_body_ratio", 0.5)

    def get_name(self) -> str:
        return "shadow_line"

    def get_description(self) -> str:
        return "检测长下影线形态"

    def get_required_count(self) -> int:
        """需要足够的 K 线数据"""
        return 2

    def validate_config(self) -> bool:
        if (
            not isinstance(self.min_shadow_ratio, (int, float))
            or self.min_shadow_ratio <= 0
            or self.min_shadow_ratio > 1
        ):
            print(f"[WARN] min_shadow_ratio 配置无效，使用默认值 0.5")
            self.min_shadow_ratio = 0.5

        if (
            not isinstance(self.max_upper_shadow_ratio, (int, float))
            or self.max_upper_shadow_ratio <= 0
            or self.max_upper_shadow_ratio > 1
        ):
            print(f"[WARN] max_upper_shadow_ratio 配置无效，使用默认值 0.3")
            self.max_upper_shadow_ratio = 0.3

        if (
            not isinstance(self.max_body_ratio, (int, float))
            or self.max_body_ratio <= 0
            or self.max_body_ratio > 1
        ):
            print(f"[WARN] max_body_ratio 配置无效，使用默认值 0.5")
            self.max_body_ratio = 0.5

        return True

    def check(
        self, stock_code: str, stock_name: str = None, df: Optional[pd.DataFrame] = None
    ) -> List[Dict[str, Any]]:
        """检查是否为长下影线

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

        for i in range(0, len(df)):
            row = df.iloc[i]

            if self._is_shadow_line(row):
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

    def _is_shadow_line(self, row) -> bool:
        """判断是否为长下影线

        条件：
        1. 下影线比例 >= min_shadow_ratio
        2. 上影线比例 <= max_upper_shadow_ratio
        3. 实体比例 <= max_body_ratio
        """
        high = row["high"]
        low = row["low"]
        open_price = row["open"]
        close = row["close"]

        kline_height = high - low
        if kline_height < 1e-6:
            return False

        body_height = abs(close - open_price)
        body_bottom = min(open_price, close)
        body_top = max(open_price, close)

        lower_shadow = body_bottom - low
        upper_shadow = high - body_top

        lower_shadow_ratio = lower_shadow / kline_height
        upper_shadow_ratio = upper_shadow / kline_height
        body_ratio = body_height / kline_height

        return (
            lower_shadow_ratio >= self.min_shadow_ratio
            and upper_shadow_ratio <= self.max_upper_shadow_ratio
            and body_ratio <= self.max_body_ratio
        )
