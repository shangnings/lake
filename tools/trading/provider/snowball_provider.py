"""
雪球数据提供者实现

基于 pysnowball 库实现数据提供者接口
"""

from typing import Dict, List, Optional, Any
import pandas as pd
import pysnowball as ball

from .base import BaseProvider


class SnowballProvider(BaseProvider):
    """雪球数据提供者"""

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        """初始化雪球提供者

        Args:
            config: 配置字典，必须包含 token 参数
                    token 格式："xq_a_token=xxx;u=xxx"
                    可从雪球网站 Cookie 中获取
        """
        super().__init__(config)
        token = config.get("token") if config else None
        if not token:
            raise ValueError(
                "雪球提供者需要配置 token 参数，格式：'xq_a_token=xxx;u=xxx'"
            )
        ball.set_token(token)

    def get_kline_history(
        self,
        symbol: str,
        period: str = "daily",
        count: int = 100,
        as_dataframe: bool = True,
    ) -> Optional[pd.DataFrame]:
        """获取 K 线历史数据

        Args:
            symbol: 股票代码 (SH600000/SZ002027/9868.HK 格式)
            period: K 线周期 (daily, weekly, monthly)
            count: 获取数量
            as_dataframe: 是否返回 DataFrame

        Returns:
            K 线数据，失败返回 None
        """
        period_map = {
            "day": "day",  # 日 K
            "week": "week",  # 周 K
            "month": "month",  # 月 K
            "1m": "1m",  # 1 分钟
            "30m": "30m",  # 30 分钟
            "60m": "60m",  # 60 分钟
        }
        period_str = period_map.get(period.lower(), "day")

        # 转换股票代码格式：600988.SH -> SH600988, 000001.SZ -> SZ000001, 9868.HK -> HK9868
        if symbol.endswith(".SH"):
            symbol = "SH" + symbol[:-3]
        elif symbol.endswith(".SZ"):
            symbol = "SZ" + symbol[:-3]
        elif symbol.endswith(".HK"):
            symbol = "HK" + symbol[:-3]

        try:
            data = ball.kline(symbol=symbol, days=count)

            if not data or data.get("error_code") != 0:
                return None

            # 雪球 API 返回的是 item 而不是 items
            items = data.get("data", {}).get("item", [])
            if not items:
                return None

            # 解析数据
            column = data.get("data", {}).get("column", [])
            df_data = []
            from datetime import datetime

            for row in items:
                row_dict = dict(zip(column, row))
                # 雪球返回 timestamp 是毫秒级时间戳
                timestamp = row_dict.get("timestamp")
                date_str = (
                    datetime.fromtimestamp(timestamp / 1000).strftime("%Y-%m-%d")
                    if timestamp
                    else None
                )
                df_data.append(
                    {
                        "date": date_str,
                        "open": float(row_dict.get("open", 0)),
                        "close": float(row_dict.get("close", 0)),
                        "high": float(row_dict.get("high", 0)),
                        "low": float(row_dict.get("low", 0)),
                        "volume": float(row_dict.get("volume", 0)),
                        "amount": float(row_dict.get("amount", 0)),
                    }
                )

            df = pd.DataFrame(df_data)
            if df.empty:
                return None

            if as_dataframe:
                df = self._preprocess_kline_data(df)

            return df
        except Exception as e:
            print(f"[ERROR] 获取 K 线数据失败 {symbol}: {e}")
            return None

    def _preprocess_kline_data(self, df: pd.DataFrame) -> pd.DataFrame:
        """预处理 K 线数据"""

        df["open"] = pd.to_numeric(df["open"], errors="coerce")
        df["close"] = pd.to_numeric(df["close"], errors="coerce")
        df["high"] = pd.to_numeric(df["high"], errors="coerce")
        df["low"] = pd.to_numeric(df["low"], errors="coerce")
        df["volume"] = pd.to_numeric(df["volume"], errors="coerce")
        df["amount"] = pd.to_numeric(df["amount"], errors="coerce")

        df = df.dropna(subset=["open", "high", "low", "close", "volume"]).reset_index(
            drop=True
        )

        print(f"[DEBUG] After preprocess: {len(df)} rows")

        return df

    def get_all_stocks(self) -> Dict[str, str]:
        """获取所有股票信息

        Returns:
            抛出 NotImplementedError，雪球 API 不支持获取全量股票列表
        """
        raise NotImplementedError(
            "雪球 API 不支持获取全量股票列表。"
            "请使用其他数据提供者（如 TickFlowProvider）获取股票列表。"
        )

    def get_stock_info(self, symbol: str) -> Optional[Dict[str, Any]]:
        """获取股票基础信息

        Args:
            symbol: 股票代码 (SH600000/SZ002027 格式)

        Returns:
            股票信息字典，失败返回 None
        """
        try:
            data = ball.quote_detail(symbol)

            if not data or "error_code" in data:
                return None

            quote = data.get("data", {}).get("quote", {})
            if not quote:
                return None

            return {
                "symbol": quote.get("symbol", symbol),
                "name": quote.get("name", ""),
                "exchange": quote.get("exchange", ""),
                "code": quote.get("code", ""),
                "current": quote.get("current"),
                "percent": quote.get("percent"),
                "pe_ttm": quote.get("pe_ttm"),
                "pb": quote.get("pb"),
                "market_capital": quote.get("market_capital"),
            }
        except Exception as e:
            print(f"[ERROR] 获取 K 线数据失败 {symbol}: {e}")
            import traceback

            traceback.print_exc()
            return None
