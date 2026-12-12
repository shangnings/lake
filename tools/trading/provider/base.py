"""
数据提供者基类

定义数据提供者的标准接口
"""

from abc import ABC, abstractmethod
from typing import Dict, List, Optional, Any
import pandas as pd


class BaseProvider(ABC):
    """数据提供者基类"""

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        """初始化数据提供者

        Args:
            config: 配置字典，可包含 API key 等参数
        """
        self.config = config or {}

    @abstractmethod
    def get_kline_history(
        self,
        symbol: str,
        period: str = "daily",
        count: int = 100,
        as_dataframe: bool = True,
    ) -> Optional[pd.DataFrame]:
        """获取 K 线历史数据

        Args:
            symbol: 股票代码
            period: K 线周期 (daily, weekly, monthly)
            count: 获取数量
            as_dataframe: 是否返回 DataFrame

        Returns:
            K 线数据，失败返回 None
        """
        pass

    @abstractmethod
    def get_all_stocks(self) -> Dict[str, str]:
        """获取所有股票信息

        Returns:
            字典，key 为股票代码，value 为股票名称
        """
        pass

    @abstractmethod
    def get_stock_info(self, symbol: str) -> Optional[Dict[str, Any]]:
        """获取股票基础信息

        Args:
            symbol: 股票代码

        Returns:
            股票信息字典，失败返回 None
        """
        pass

    def get_name(self) -> str:
        """获取数据提供者名称

        Returns:
            str: 提供者名称
        """
        return self.__class__.__name__
