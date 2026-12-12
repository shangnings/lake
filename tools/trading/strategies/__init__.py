from .base import BaseStrategy
from .shadow_line import ShadowLineStrategy
from .macd_divergence import MACDDivergenceStrategy
from .golden_needle import GoldenNeedleStrategy
from .simple_volume_spike import SimpleVolumeSpikeStrategy
from typing import Optional


__all__ = [
    "BaseStrategy",
    "ShadowLineStrategy",
    "MACDDivergenceStrategy",
    "GoldenNeedleStrategy",
    "SimpleVolumeSpikeStrategy",
    "get_strategy",
]


def get_strategy(name: str, config: Optional[dict] = None):
    strategies = {
        "shadow_line": ShadowLineStrategy,
        "macd_divergence": MACDDivergenceStrategy,
        "golden_needle": GoldenNeedleStrategy,
        "simple_volume_spike": SimpleVolumeSpikeStrategy,
    }

    if name not in strategies:
        raise ValueError(f"不支持的策略：{name}。可用策略：{list(strategies.keys())}")

    strategy_class = strategies[name]
    return strategy_class(config)
