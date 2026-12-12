from .base import BaseStrategy
from typing import Dict, Any, Optional, List
import pandas as pd
import numpy as np


class MACDDivergenceStrategy(BaseStrategy):
    """MACD 底背离策略

    检测标准：
    1. 价格创新低（当前低点 < N 天前低点）
    2. DIF 未创新低（当前 DIF > N 天前 DIF）
    3. DIF 在零轴下方
    4. 可选：出现金叉信号（DIF 上穿 DEA）
    5. 可选：成交量放大确认
    """

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        super().__init__(config)
        self.fast_period = self.config.get("fast_period", 12)
        self.slow_period = self.config.get("slow_period", 26)
        self.signal_period = self.config.get("signal_period", 9)
        self.lookback_days = self.config.get("lookback_days", 10)
        self.require_golden_cross = self.config.get("require_golden_cross", False)
        self.require_volume_spike = self.config.get("require_volume_spike", False)
        self.volume_ratio_threshold = self.config.get("volume_ratio_threshold", 1.5)
        self.volume_ma_days = self.config.get("volume_ma_days", 5)
        self.min_divergence_strength = self.config.get("min_divergence_strength", 0.01)

    def get_name(self) -> str:
        return "macd_divergence"

    def get_description(self) -> str:
        return "检测 MACD 底背离形态（价格新低而 DIF 未创新低）"

    def get_required_count(self) -> int:
        return self.slow_period + self.lookback_days + self.volume_ma_days + 10

    def validate_config(self) -> bool:
        if self.fast_period >= self.slow_period:
            print("[WARN] fast_period 应小于 slow_period")
            return False
        if self.lookback_days < 5:
            print("[WARN] lookback_days 应至少为 5 天")
            return False
        return True

    def check(
        self, stock_code: str, stock_name: str = None, df: Optional[pd.DataFrame] = None
    ) -> List[Dict[str, Any]]:

        if df is None or len(df) < self.get_required_count():
            return []

        df = self._calculate_macd(df)
        df = self._calculate_volume_ma(df)

        if df["dif"].isnull().any() or df["volume_ma"].isnull().any():
            return []

        results = []

        for i in range(self.get_required_count() - 10, len(df)):
            divergence_info = self._check_bottom_divergence(df, i)
            if divergence_info:
                row = df.iloc[i]
                volume_ratio = float(row["volume"] / row["volume_ma"]) if row["volume_ma"] > 0 else 0
                dif_strength = float((row["dif"] - divergence_info["past_dif"]) / abs(divergence_info["past_dif"])) if divergence_info["past_dif"] != 0 else 0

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
                        "dif": float(row["dif"]),
                        "dea": float(row["dea"]),
                        "macd": float(row["macd"]),
                        "past_low": float(divergence_info["past_low"]),
                        "current_low": float(divergence_info["current_low"]),
                        "past_dif": float(divergence_info["past_dif"]),
                        "current_dif": float(divergence_info["current_dif"]),
                        "price_change_ratio": float((divergence_info["current_low"] - divergence_info["past_low"]) / divergence_info["past_low"] * 100),
                        "dif_change_ratio": float((divergence_info["current_dif"] - divergence_info["past_dif"]) / abs(divergence_info["past_dif"]) * 100) if divergence_info["past_dif"] != 0 else 0,
                        "volume_ratio": volume_ratio,
                        "divergence_strength": dif_strength,
                        "golden_cross": divergence_info["golden_cross"],
                    }
                )

        return results

    def _calculate_macd(self, df: pd.DataFrame) -> pd.DataFrame:
        close = df["close"].astype(float)

        exp1 = close.ewm(span=self.fast_period, adjust=False).mean()
        exp2 = close.ewm(span=self.slow_period, adjust=False).mean()

        df["dif"] = exp1 - exp2
        df["dea"] = df["dif"].ewm(span=self.signal_period, adjust=False).mean()
        df["macd"] = (df["dif"] - df["dea"]) * 2

        return df

    def _calculate_volume_ma(self, df: pd.DataFrame) -> pd.DataFrame:
        df["volume_ma"] = df["volume"].rolling(window=self.volume_ma_days).mean()
        return df

    def _check_golden_cross(self, df: pd.DataFrame, index: int) -> bool:
        if index < 1:
            return False
        
        current_dif = df.iloc[index]["dif"]
        current_dea = df.iloc[index]["dea"]
        prev_dif = df.iloc[index - 1]["dif"]
        prev_dea = df.iloc[index - 1]["dea"]

        return prev_dif < prev_dea and current_dif > current_dea

    def _check_volume_spike(self, df: pd.DataFrame, index: int) -> bool:
        current_volume = df.iloc[index]["volume"]
        volume_ma = df.iloc[index]["volume_ma"]
        
        if volume_ma <= 0:
            return False
        
        volume_ratio = current_volume / volume_ma
        return volume_ratio >= self.volume_ratio_threshold

    def _find_recent_low(self, df: pd.DataFrame, index: int, lookback: int) -> tuple:
        """查找 lookback 天内的最低点及其位置"""
        lows = df["low"].iloc[index - lookback:index + 1].values
        low_idx = np.argmin(lows)
        return float(lows[low_idx]), index - lookback + low_idx

    def _check_bottom_divergence(self, df: pd.DataFrame, index: int) -> Optional[Dict[str, Any]]:
        lookback = self.lookback_days

        if index < lookback:
            return None

        current_low = float(df.iloc[index]["low"])
        past_low = float(df.iloc[index - lookback]["low"])

        current_dif = float(df.iloc[index]["dif"])
        past_dif = float(df.iloc[index - lookback]["dif"])

        price_lower = current_low < past_low
        dif_higher = current_dif > past_dif
        dif_below_zero = current_dif < 0

        if not (price_lower and dif_higher and dif_below_zero):
            return None

        divergence_strength = (current_dif - past_dif) / abs(past_dif) if past_dif != 0 else 0
        if divergence_strength < self.min_divergence_strength:
            return None

        golden_cross = False
        if self.require_golden_cross:
            golden_cross = self._check_golden_cross(df, index)
            if not golden_cross:
                return None
        else:
            golden_cross = self._check_golden_cross(df, index)

        if self.require_volume_spike:
            if not self._check_volume_spike(df, index):
                return None

        return {
            "past_low": past_low,
            "current_low": current_low,
            "past_dif": past_dif,
            "current_dif": current_dif,
            "golden_cross": golden_cross,
        }
