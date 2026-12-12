"""
TickFlow 数据提供者实现

基于 TickFlow SDK 实现数据提供者接口
"""

from typing import Dict, List, Optional, Any
import pandas as pd

from .base import BaseProvider


class TickFlowProvider(BaseProvider):
    """TickFlow 数据提供者"""

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        """初始化 TickFlow 提供者

        Args:
            config: 配置字典，可包含 api_key 参数
        """
        super().__init__(config)
        api_key = config.get("api_key") if config else None
        self.tf = self._init_tickflow(api_key)

    def _init_tickflow(self, api_key: Optional[str] = None):
        """初始化 TickFlow 实例"""
        from tickflow import TickFlow

        if api_key:
            return TickFlow(api_key=api_key)
        else:
            return TickFlow.free()

    def get_kline_history(
        self,
        symbol: str,
        period: str = "daily",
        count: int = 100,
        as_dataframe: bool = True,
    ) -> Optional[pd.DataFrame]:
        """获取 K 线历史数据"""
        period_map = {"day": "1d", "week": "1w", "month": "1M"}
        period_str = period_map.get(period.lower(), "1d")

        try:
            df = self.tf.klines.get(
                symbol=symbol, period=period_str, count=count, as_dataframe=as_dataframe
            )

            if df is None or (hasattr(df, "empty") and df.empty):
                return None

            if as_dataframe:
                df = self._preprocess_kline_data(df)

            return df
        except Exception as e:
            print(f"[ERROR] 获取 K 线数据失败 {symbol}: {e}")
            return None

    def _preprocess_kline_data(self, df: pd.DataFrame) -> pd.DataFrame:
        """预处理 K 线数据"""
        df["volume"] = pd.to_numeric(df["volume"], errors="coerce")
        df["close"] = pd.to_numeric(df["close"], errors="coerce")
        df["open"] = pd.to_numeric(df["open"], errors="coerce")
        df["high"] = pd.to_numeric(df["high"], errors="coerce")
        df["low"] = pd.to_numeric(df["low"], errors="coerce")

        df = df.dropna(subset=["open", "high", "low", "close", "volume"]).reset_index(
            drop=True
        )

        if "trade_date" in df.columns:
            df["date"] = df["trade_date"]
        elif isinstance(df.index, pd.DatetimeIndex):
            df["date"] = df.index.strftime("%Y-%m-%d")
        else:
            df["date"] = df.index.astype(str)

        return df

    def get_all_stocks(self) -> Dict[str, str]:
        """获取所有股票信息"""
        stocks_dict = {}

        try:
            exchanges = [
                ("SH", "上交所"),
                ("SZ", "深交所"),
                ("HK", "香港市场"),
            ]

            for exchange_code, exchange_name in exchanges:
                try:
                    instruments = self.tf.exchanges.get_instruments(
                        exchange_code, instrument_type="stock"
                    )

                    if instruments is None or len(instruments) == 0:
                        print(f"{exchange_name}无股票数据")
                        continue

                    count = len(instruments)
                    print(f"{exchange_name}共 {count} 只标的")

                    for row in instruments:
                        symbol = row.get("symbol", "")
                        name = row.get("name", "")
                        if symbol and name:
                            stocks_dict[symbol] = name

                    print(f"成功获取 {exchange_name} {count} 只股票")
                except Exception as e:
                    print(f"{exchange_name}获取失败：{e}")
                    continue

            print(f"成功获取全部 {len(stocks_dict)} 只股票")
            return stocks_dict
        except Exception as e:
            print(f"[ERROR] 获取全部股票失败：{e}")
            return {}

    def get_stock_info(self, symbol: str) -> Optional[Dict[str, Any]]:
        """获取股票基础信息"""
        try:
            exchange = symbol.split(".")[-1] if "." in symbol else "SH"
            stock_code = symbol.replace(f".{exchange}", "")

            instruments = self.tf.exchanges.get_instruments(
                exchange, instrument_type="stock"
            )

            if instruments:
                for row in instruments:
                    if row.get("symbol") == symbol:
                        return {
                            "symbol": row.get("symbol"),
                            "name": row.get("name"),
                            "exchange": exchange,
                            "code": stock_code,
                        }

            return None
        except Exception as e:
            print(f"[ERROR] 获取股票信息失败 {symbol}: {e}")
            return None
