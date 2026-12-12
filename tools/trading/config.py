"""
配置管理模块

负责加载和管理 config.json 中的配置
"""

import json
import os
from typing import Any, Dict


class ConfigManager:
    """配置管理器"""

    def __init__(self, config_path: str = "config.json"):
        """初始化配置管理器

        Args:
            config_path: 配置文件路径
        """
        self.config_path = config_path
        self.config = self._load_config()

    def _load_config(self) -> Dict[str, Any]:
        """加载配置文件

        Returns:
            配置字典
        """
        if not os.path.exists(self.config_path):
            print(f"[WARN] 配置文件不存在：{self.config_path}")
            return {}

        try:
            with open(self.config_path, "r", encoding="utf-8") as f:
                return json.load(f)
        except json.JSONDecodeError as e:
            print(f"[ERROR] 配置文件格式错误：{e}")
            return {}
        except Exception as e:
            print(f"[ERROR] 读取配置文件失败：{e}")
            return {}

    def get_provider_config(self, provider_name: str) -> Dict[str, Any]:
        """获取指定提供者的配置

        Args:
            provider_name: 提供者名称 (tickflow, snowball)

        Returns:
            配置字典
        """
        providers = self.config.get("providers", {})
        return providers.get(provider_name, {})

    def get_detector_config(self) -> Dict[str, Any]:
        """获取检测器配置

        Returns:
            配置字典
        """
        return self.config.get("detector", {})

    def get_backtest_config(self) -> Dict[str, Any]:
        """获取回测配置

        Returns:
            配置字典
        """
        return self.config.get("backtest", {})

    def get_strategy_config(self, strategy_name: str) -> Dict[str, Any]:
        """获取指定策略的配置

        Args:
            strategy_name: 策略名称

        Returns:
            策略配置字典
        """
        strategies = self.config.get("detector", {}).get("strategies", {})
        return strategies.get(strategy_name, {})

    def get_all_strategies_config(self) -> Dict[str, Any]:
        """获取所有策略配置

        Returns:
            策略配置字典
        """
        return self.config.get("detector", {}).get("strategies", {})


# 全局配置实例
_config_instance = None


def get_config(config_path: str = "config.json") -> ConfigManager:
    """获取配置管理器实例

    Args:
        config_path: 配置文件路径

    Returns:
        ConfigManager 实例
    """
    global _config_instance
    if _config_instance is None:
        _config_instance = ConfigManager(config_path)
    return _config_instance


def load_config(config_path: str = "config.json") -> Dict[str, Any]:
    """加载配置文件

    Args:
        config_path: 配置文件路径

    Returns:
        配置字典
    """
    manager = ConfigManager(config_path)
    return manager.config
