"""
数据提供者模块

提供统一的数据访问接口
"""

from .base import BaseProvider
from .tickflow_provider import TickFlowProvider
from .snowball_provider import SnowballProvider
from .akshare_provider import AkshareProvider


__all__ = [
    "BaseProvider",
    "TickFlowProvider",
    "SnowballProvider",
    "AkshareProvider",
    "get_provider",
]


def get_provider(name: str, config: dict = None) -> BaseProvider:
    """获取数据提供者实例

    Args:
        name: 提供者名称 (tickflow, snowball, akshare)
        config: 配置字典

    Returns:
        BaseProvider: 数据提供者实例

    Raises:
        ValueError: 不支持的提供者名称
    """
    providers = {
        "tickflow": TickFlowProvider,
        "snowball": SnowballProvider,
        "akshare": AkshareProvider,
    }

    if name not in providers:
        raise ValueError(
            f"不支持的数据提供者：{name}。可用提供者：{list(providers.keys())}"
        )

    provider_class = providers[name]
    return provider_class(config)
