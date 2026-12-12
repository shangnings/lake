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
    "list_strategies",
]


STRATEGIES = {
    "shadow_line": ShadowLineStrategy,
    "macd_divergence": MACDDivergenceStrategy,
    "golden_needle": GoldenNeedleStrategy,
    "simple_volume_spike": SimpleVolumeSpikeStrategy,
}


def get_strategy(name: str, config: Optional[dict] = None):
    if name not in STRATEGIES:
        raise ValueError(f"不支持的策略：{name}。可用策略：{list(STRATEGIES.keys())}")

    strategy_class = STRATEGIES[name]
    return strategy_class(config)


def list_strategies():
    """返回可由 Python 服务执行的策略目录。"""
    return [
        {
            "code": code,
            "name": strategy_class({}).get_description(),
            "class": strategy_class.__name__,
        }
        for code, strategy_class in STRATEGIES.items()
    ]
