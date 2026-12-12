"""
AKShare 数据提供者实现

基于 AKShare 库实现数据提供者接口
"""

from typing import Dict, List, Optional, Any
import pandas as pd
import logging

from .base import BaseProvider

logger = logging.getLogger(__name__)


class AkshareProvider(BaseProvider):
    """AKShare 数据提供者"""

    def __init__(self, config: Optional[Dict[str, Any]] = None):
        """初始化 AKShare 提供者

        Args:
            config: 配置字典（AKShare 不需要特殊配置）
        """
        super().__init__(config)
        self.ak = None
        self.connected = False
        self._initialize_akshare()

    def _initialize_akshare(self) -> None:
        """初始化 AKShare 连接"""
        try:
            import akshare as ak
            import requests
            import time

            # 尝试导入 curl_cffi，如果可用则使用它来绕过反爬虫
            try:
                from curl_cffi import requests as curl_requests

                use_curl_cffi = True
                logger.info("🔧 检测到 curl_cffi，将使用它来模拟真实浏览器 TLS 指纹")
            except ImportError:
                use_curl_cffi = False
                logger.warning(
                    "⚠️ curl_cffi 未安装，将使用标准 requests（可能被反爬虫拦截）"
                )
                logger.warning("   建议安装：pip install curl-cffi")

            # 修复 AKShare 的 bug：设置 requests 的默认 headers，并添加请求延迟
            if not hasattr(requests, "_akshare_headers_patched"):
                original_get = requests.get
                last_request_time = {"time": 0}

                def patched_get(url, **kwargs):
                    """包装 requests.get 方法，自动添加必要的 headers 和请求延迟"""
                    if "eastmoney.com" in url:
                        current_time = time.time()
                        time_since_last_request = (
                            current_time - last_request_time["time"]
                        )
                        if time_since_last_request < 0.5:
                            time.sleep(0.5 - time_since_last_request)
                        last_request_time["time"] = time.time()

                    if use_curl_cffi and "eastmoney.com" in url:
                        try:
                            curl_kwargs = {
                                "timeout": kwargs.get("timeout", 10),
                                "impersonate": "chrome120",
                            }
                            if "params" in kwargs:
                                curl_kwargs["params"] = kwargs["params"]
                            if "data" in kwargs:
                                curl_kwargs["data"] = kwargs["data"]
                            if "json" in kwargs:
                                curl_kwargs["json"] = kwargs["json"]
                            response = curl_requests.get(url, **curl_kwargs)
                            return response
                        except Exception as e:
                            error_msg = str(e)
                            if (
                                "invalid library" not in error_msg
                                and "400" not in error_msg
                            ):
                                logger.warning(
                                    f"⚠️ curl_cffi 请求失败，回退到标准 requests: {e}"
                                )

                    if "headers" not in kwargs or kwargs["headers"] is None:
                        kwargs["headers"] = {
                            "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
                            "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8",
                            "Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8",
                            "Accept-Encoding": "gzip, deflate, br",
                            "Referer": "https://www.eastmoney.com/",
                            "Connection": "keep-alive",
                        }
                    elif isinstance(kwargs["headers"], dict):
                        if "User-Agent" not in kwargs["headers"]:
                            kwargs["headers"]["User-Agent"] = (
                                "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
                            )
                        if "Referer" not in kwargs["headers"]:
                            kwargs["headers"]["Referer"] = "https://www.eastmoney.com/"

                    max_retries = 3
                    for attempt in range(max_retries):
                        try:
                            return original_get(url, **kwargs)
                        except Exception as e:
                            error_str = str(e)
                            is_ssl_error = (
                                "SSL" in error_str
                                or "ssl" in error_str
                                or "UNEXPECTED_EOF_WHILE_READING" in error_str
                            )
                            if is_ssl_error and attempt < max_retries - 1:
                                wait_time = 0.5 * (attempt + 1)
                                time.sleep(wait_time)
                                continue
                            else:
                                raise

                requests.get = patched_get
                requests._akshare_headers_patched = True

                if use_curl_cffi:
                    logger.info(
                        "🔧 已修复 AKShare 的 headers 问题，使用 curl_cffi 模拟真实浏览器（Chrome 120）"
                    )
                else:
                    logger.info(
                        "🔧 已修复 AKShare 的 headers 问题，并添加请求延迟（0.5 秒）"
                    )

            self.ak = ak
            self.connected = True
            logger.info("✅ AKShare 连接成功")

        except ImportError as e:
            logger.error(f"❌ AKShare 未安装：{e}")
            self.connected = False
        except Exception as e:
            logger.error(f"❌ AKShare 初始化失败：{e}")
            self.connected = False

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
        if not self.connected:
            logger.error("AKShare 未连接")
            return None

        try:
            logger.debug(f"📊 获取{symbol}历史数据：{period}, count={count}")

            period_map = {"daily": "daily", "weekly": "weekly", "monthly": "monthly"}
            ak_period = period_map.get(period.lower(), "daily")

            def fetch_historical_data():
                return self.ak.stock_zh_a_hist(
                    symbol=symbol,
                    period=ak_period,
                    start_date="20000101",
                    end_date="20991231",
                    adjust="qfq",
                )

            hist_df = self._execute_with_retry(fetch_historical_data, max_retries=3)

            if hist_df is None or hist_df.empty:
                logger.warning(f"⚠️ {symbol}历史数据为空")
                return None

            hist_df = self._standardize_historical_columns(hist_df, symbol)

            if count and len(hist_df) > count:
                hist_df = hist_df.tail(count)

            if not as_dataframe:
                return hist_df.to_dict("records")

            return hist_df

        except Exception as e:
            logger.error(f"❌ 获取{symbol}历史数据失败：{e}")
            return None

    def _standardize_historical_columns(
        self, df: pd.DataFrame, code: str
    ) -> pd.DataFrame:
        """标准化历史数据列名"""
        try:
            logger.debug(f"原始列名：{list(df.columns)}")

            column_mapping = {
                "日期": "date",
                "股票代码": "code",
                "开盘": "open",
                "收盘": "close",
                "最高": "high",
                "最低": "low",
                "成交量": "volume",
                "成交额": "amount",
                "振幅": "amplitude",
                "涨跌幅": "change_percent",
                "涨跌额": "change",
                "换手率": "turnover",
            }

            df = df.rename(columns=column_mapping)
            df["code"] = code

            if "date" in df.columns:
                df["date"] = pd.to_datetime(df["date"])

            numeric_columns = ["open", "close", "high", "low", "volume", "amount"]
            for col in numeric_columns:
                if col in df.columns:
                    df[col] = pd.to_numeric(df[col], errors="coerce").fillna(0)

            logger.debug(f"标准化后列名：{list(df.columns)}")
            return df

        except Exception as e:
            logger.error(f"标准化{code}历史数据列名失败：{e}")
            return df

    def _execute_with_retry(self, func, max_retries: int = 3) -> Any:
        """执行函数并带重试机制"""
        import time

        for attempt in range(max_retries):
            try:
                return func()
            except Exception as e:
                if attempt < max_retries - 1:
                    wait_time = 0.5 * (attempt + 1)
                    time.sleep(wait_time)
                    logger.warning(
                        f"⚠️ 请求失败，{wait_time}秒后重试 (尝试{attempt + 1}/{max_retries})"
                    )
                else:
                    raise

    def get_all_stocks(self) -> Dict[str, str]:
        """获取所有股票信息

        Returns:
            字典，key 为股票代码，value 为股票名称
        """
        if not self.connected:
            logger.error("AKShare 未连接")
            return {}

        try:
            logger.info("📋 获取 AKShare 股票列表...")

            def fetch_stock_list():
                return self.ak.stock_info_a_code_name()

            stock_df = self._execute_with_retry(fetch_stock_list, max_retries=3)

            if stock_df is None or stock_df.empty:
                logger.warning("⚠️ AKShare 股票列表为空")
                return {}

            stock_dict = {}
            for _, row in stock_df.iterrows():
                code = str(row.get("code", ""))
                name = str(row.get("name", ""))
                if code and name:
                    stock_dict[code] = name

            logger.info(f"✅ AKShare 股票列表获取成功：{len(stock_dict)}只股票")
            return stock_dict

        except Exception as e:
            logger.error(f"❌ AKShare 获取股票列表失败：{e}")
            return {}

    def get_stock_info(self, symbol: str) -> Optional[Dict[str, Any]]:
        """获取股票基础信息

        Args:
            symbol: 股票代码

        Returns:
            股票信息字典，失败返回 None
        """
        if not self.connected:
            logger.error("AKShare 未连接")
            return None

        try:
            logger.debug(f"📊 获取{symbol}基础信息...")

            def fetch_individual_info():
                return self.ak.stock_individual_info_em(symbol=symbol)

            stock_info_df = self._execute_with_retry(
                fetch_individual_info, max_retries=3
            )

            if stock_info_df is None or stock_info_df.empty:
                # 尝试从股票列表获取
                all_stocks = self.get_all_stocks()
                if symbol in all_stocks:
                    return {
                        "code": symbol,
                        "name": all_stocks[symbol],
                        "area": "未知",
                        "industry": "未知",
                        "market": self._determine_market(symbol),
                    }
                return None

            info = {"code": symbol}

            name_row = stock_info_df[stock_info_df["item"] == "股票简称"]
            if not name_row.empty:
                info["name"] = str(name_row["value"].iloc[0])

            industry_row = stock_info_df[stock_info_df["item"] == "所属行业"]
            if not industry_row.empty:
                info["industry"] = str(industry_row["value"].iloc[0])

            area_row = stock_info_df[stock_info_df["item"] == "所属地区"]
            if not area_row.empty:
                info["area"] = str(area_row["value"].iloc[0])

            list_date_row = stock_info_df[stock_info_df["item"] == "上市时间"]
            if not list_date_row.empty:
                info["list_date"] = str(list_date_row["value"].iloc[0])

            info["market"] = self._determine_market(symbol)

            logger.debug(f"✅ {symbol}基础信息获取成功")
            return info

        except Exception as e:
            logger.error(f"❌ 获取{symbol}基础信息失败：{e}")
            return None

    def _determine_market(self, code: str) -> str:
        """根据股票代码判断市场"""
        if code.startswith(("60", "68")):
            return "上海证券交易所"
        elif code.startswith(("00", "30")):
            return "深圳证券交易所"
        elif code.startswith("8"):
            return "北京证券交易所"
        else:
            return "未知市场"

    def is_available(self) -> bool:
        """检查数据源是否可用

        Returns:
            bool: 是否可用
        """
        return self.connected
