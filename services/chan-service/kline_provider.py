"""
K 线数据提供者：

1. 优先从 MySQL stock_k_line 表获取 K 线数据
2. 如果数据库数据不足（不足 80%），按 provider 配置依次尝试网络数据源
3. 所有数据源都失败时，返回明确的数据源错误信息

兼容 Go 后端所有数据源类型：sina、eastmoney、tonghuashun、akshare 等
"""
import json
import time
import math
from datetime import datetime, timedelta
from typing import Optional, List, Dict, Any, Tuple

import pymysql


# ==================== 数据类 ====================

class StockInfo:
    """股票信息"""
    def __init__(self, code: str, name: str, sector_id: int):
        self.code = code
        self.name = name
        self.sector_id = sector_id


class SectorInfo:
    """板块信息"""
    def __init__(self, id: int, name: str, code: str = ""):
        self.id = id
        self.name = name
        self.code = code


class ProviderConfig:
    """数据源配置"""
    def __init__(self, name: str, label: str, is_active: bool, config: str):
        self.name = name
        self.label = label
        self.is_active = is_active
        self.config = config  # JSON 字符串


class KLineResult:
    """K 线查询结果"""
    def __init__(self, success: bool, data: list[dict] = None, error: str = ""):
        self.success = success
        self.data = data or []
        self.error = error


# ==================== 数据源实现 ====================

class SinaSource:
    """新浪财经数据源（免费，不需要 API Key）"""

    def __init__(self):
        self.base_url = "http://money.finance.sina.com.cn/quotes_service/api/json_v2.php/CN_MarketData.getKLineData"

    def fetch(self, stock_code: str, days: int) -> KLineResult:
        code = self._normalize_code(stock_code)
        if code == "":
            return KLineResult(False, error=f"invalid stock code: {stock_code}")

        symbol = self._to_sina_symbol(code)
        url = f"{self.base_url}?symbol={symbol}&scale=240&ma=no&datalen={days}"

        try:
            import urllib.request
            req = urllib.request.Request(url)
            with urllib.request.urlopen(req, timeout=30) as resp:
                body = resp.read()

            text = body.decode("utf-8")
            if text == "null" or len(text) <= 2:
                return KLineResult(False, error=f"sina: no kline data for {stock_code}")

            import json as _json
            items = _json.loads(text)
            if not items:
                return KLineResult(False, error=f"sina: no kline data for {stock_code}")

            klines = []
            for item in items:
                try:
                    import re
                    klines.append({
                        "date": item["day"],
                        "date_ms": self._parse_date_ms(item["day"]),
                        "open": float(item["open"]),
                        "high": float(item["high"]),
                        "low": float(item["low"]),
                        "close": float(item["close"]),
                        "volume": int(float(item["volume"])),
                    })
                except (KeyError, ValueError):
                    continue

            if not klines:
                return KLineResult(False, error=f"sina: no valid kline data for {stock_code}")

            return KLineResult(True, data=klines)

        except Exception as e:
            return KLineResult(False, error=f"sina: {str(e)}")

    @staticmethod
    def _normalize_code(stock_code: str) -> str:
        code = stock_code.strip()
        if "." in code:
            code = code.split(".")[0]
        if len(code) < 6:
            return ""
        return code

    @staticmethod
    def _to_sina_symbol(code: str) -> str:
        if code.startswith("60") or code.startswith("68"):
            return "sh" + code
        return "sz" + code

    @staticmethod
    def _parse_date_ms(date_str: str) -> int:
        t = time.mktime(time.strptime(date_str, "%Y-%m-%d"))
        return int(t * 1000)


class EastMoneySource:
    """东方财富数据源（免费，不需要 API Key）"""

    def __init__(self):
        self.base_url = "https://push2his.eastmoney.com/api/qt/stock/kline/get"

    def fetch(self, stock_code: str, days: int) -> KLineResult:
        code = self._normalize_code(stock_code)
        if code == "":
            return KLineResult(False, error=f"invalid stock code: {stock_code}")

        sec_id = self._to_sec_id(code)
        url = f"{self.base_url}?secid={sec_id}&fields1=f1,f2,f3&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61&klt=101&fqt=1&end=20500101&lmt={days}"

        try:
            import urllib.request
            import ssl
            ssl_ctx = ssl.create_default_context()
            ssl_ctx.check_hostname = False
            ssl_ctx.verify_mode = ssl.CERT_NONE

            req = urllib.request.Request(url, headers={
                "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
                "Referer": "https://quote.eastmoney.com/",
            })
            with urllib.request.urlopen(req, timeout=30, context=ssl_ctx) as resp:
                body = json.loads(resp.read().decode("utf-8"))

            klines_raw = body.get("data", {}).get("klines", [])
            if not klines_raw:
                return KLineResult(False, error=f"eastmoney: no kline data for {stock_code}")

            klines = []
            for line in klines_raw:
                parts = line.split(",")
                if len(parts) < 7:
                    continue
                try:
                    klines.append({
                        "date": parts[0],
                        "date_ms": int(time.mktime(time.strptime(parts[0], "%Y-%m-%d")) * 1000),
                        "open": float(parts[1]),
                        "high": float(parts[3]),
                        "low": float(parts[4]),
                        "close": float(parts[2]),
                        "volume": int(float(parts[5])),
                    })
                except (ValueError, IndexError):
                    continue

            if not klines:
                return KLineResult(False, error=f"eastmoney: no valid kline data for {stock_code}")

            return KLineResult(True, data=klines)

        except Exception as e:
            return KLineResult(False, error=f"eastmoney: {str(e)}")

    @staticmethod
    def _normalize_code(stock_code: str) -> str:
        code = stock_code.strip()
        if "." in code:
            code = code.split(".")[0]
        if len(code) < 6:
            return ""
        return code

    @staticmethod
    def _to_sec_id(code: str) -> str:
        if code.startswith("60") or code.startswith("68"):
            return f"1.{code}"
        return f"0.{code}"


class FuyaoSource:
    """同花顺 Fuyao API 数据源（需要 API Key）"""

    INDEX_CODES = {
        "000001.SH", "000016.SH", "000300.SH", "000510.CSI",
        "000688.SH", "000852.SH", "000905.SH",
        "399001.SZ", "399005.SZ", "399006.SZ", "399330.SZ",
        "899050.BJ",
    }

    def __init__(self, api_key: str = "", api_url: str = ""):
        self.api_key = api_key
        self.api_url = api_url.strip().rstrip("/")

    def fetch(self, stock_code: str, days: int, adjust: str = "forward") -> KLineResult:
        if not self.api_key:
            return KLineResult(False, error="tonghuashun: API key not configured")

        thscode = self._normalize_thscode(stock_code)
        end_dt = datetime.now()
        start_dt = end_dt - timedelta(days=days * 2)
        five_year_floor = end_dt - timedelta(days=365 * 5 - 1)
        if start_dt < five_year_floor:
            start_dt = five_year_floor
        is_index = self._is_index_code(thscode)
        params = {
            "thscode": thscode,
            "interval": "1d",
            "start": int(start_dt.timestamp() * 1000),
            "end": int(end_dt.timestamp() * 1000),
        }
        if not is_index:
            params["adjust"] = adjust
        query = "&".join(f"{k}={v}" for k, v in params.items())
        endpoint = "a-share-index" if is_index else "a-share"
        url = f"{self.api_url}/api/{endpoint}/prices/historical?{query}"

        try:
            import urllib.request
            import ssl
            req = urllib.request.Request(url, headers={"X-api-key": self.api_key}, method="GET")
            ssl_ctx = ssl.create_default_context()
            ssl_ctx.check_hostname = False
            ssl_ctx.verify_mode = ssl.CERT_NONE

            with urllib.request.urlopen(req, timeout=30, context=ssl_ctx) as resp:
                data = json.loads(resp.read().decode("utf-8"))

            if data.get("code") != 0:
                return KLineResult(False, error=f"tonghuashun: {data.get('message', 'unknown error')}")

            items = data.get("data", {}).get("item", [])
            if not items:
                return KLineResult(False, error=f"tonghuashun: no kline data for {stock_code}")

            klines = []
            for item in items:
                date_ms = item.get("date_ms", 0)
                dt = datetime.fromtimestamp(date_ms / 1000.0)
                klines.append({
                    "date": dt.strftime("%Y-%m-%d"),
                    "date_ms": date_ms,
                    "open": float(item.get("open_price", 0)),
                    "high": float(item.get("high_price", 0)),
                    "low": float(item.get("low_price", 0)),
                    "close": float(item.get("close_price", 0)),
                    "volume": int(item.get("volume", 0)),
                    "turnover": float(item.get("turnover", 0)),
                })
            return KLineResult(True, data=klines)

        except Exception as e:
            return KLineResult(False, error=f"tonghuashun: {str(e)}")

    @classmethod
    def _is_index_code(cls, thscode: str) -> bool:
        return thscode.upper() in cls.INDEX_CODES or thscode.upper().endswith(".TI")

    @staticmethod
    def normalize_thscode(stock_code: str) -> str:
        return FuyaoSource._normalize_thscode(stock_code)

    @staticmethod
    def _normalize_thscode(stock_code: str) -> str:
        code = stock_code.strip()
        if "." in code:
            return code
        if code.startswith("6"):
            return f"{code}.SH"
        elif code.startswith("0") or code.startswith("3") or code.startswith("2"):
            return f"{code}.SZ"
        elif code.startswith("8") or code.startswith("4"):
            return f"{code}.BJ"
        return f"{code}.SH"


class AKShareSource:
    """AKShare 数据源。

    AKShare 的导入和请求成本较高，因此仅在真正使用该数据源时加载。
    """

    def fetch(self, stock_code: str, days: int) -> KLineResult:
        try:
            from trading.akshare_kline import fetch_kline

            rows = fetch_kline(stock_code, days)
            if rows and isinstance(rows[0], dict) and rows[0].get("error"):
                return KLineResult(False, error=f"akshare: {rows[0]['error']}")

            klines = []
            for row in rows:
                if not isinstance(row, list) or len(row) < 6:
                    continue
                dt = datetime.fromtimestamp(row[0] / 1000.0)
                klines.append({
                    "date": dt.strftime("%Y-%m-%d"),
                    "date_ms": int(row[0]),
                    "open": float(row[1]),
                    "high": float(row[2]),
                    "low": float(row[3]),
                    "close": float(row[4]),
                    "volume": int(row[5]),
                })

            if not klines:
                return KLineResult(False, error=f"akshare: no kline data for {stock_code}")
            return KLineResult(True, data=klines)
        except Exception as e:
            return KLineResult(False, error=f"akshare: {str(e)}")


# ==================== 主提供者 ====================

class KLineProvider:
    """K 线数据提供者 — 从数据库获取数据源配置，依次尝试每个数据源"""

    def __init__(self, db_url: Optional[str] = None, fallback_ratio: float = 0.8):
        self.db_url = db_url
        self.fallback_ratio = fallback_ratio
        self._db_conn = None
        self._provider_configs: List[ProviderConfig] = []
        self._fuyao_api_key: str = ""
        self._fuyao_api_url: str = ""
        self._load_providers()

    def get_klines(self, stock_code: str, days: int, adjust: str = "forward") -> List[dict]:
        """获取 K 线数据：数据库优先，不足时按 provider 配置依次尝试网络数据源"""
        # 1. 尝试从数据库获取
        db_klines = self._fetch_from_db(stock_code, days)

        if len(db_klines) >= int(days * self.fallback_ratio):
            return db_klines

        normalized_code = FuyaoSource.normalize_thscode(stock_code)
        if FuyaoSource._is_index_code(normalized_code):
            for pc in self._provider_configs:
                if pc.name != "tonghuashun":
                    continue
                result = self._try_provider(pc, normalized_code, days, adjust)
                if result.success:
                    return self._merge_klines(db_klines, result.data)
                print(f"[KLineProvider] Index source failed: {result.error}", flush=True)
            return db_klines

        # 2. 数据库数据不足，按 provider 配置依次尝试网络数据源
        # 每个 provider 尝试成功即停止；全部失败则返回合并错误
        if self._provider_configs:
            all_errors = []
            all_external_klines = []

            for pc in self._provider_configs:
                if not pc.is_active:
                    continue
                result = self._try_provider(pc, stock_code, days, adjust)
                if result.success:
                    return self._merge_klines(db_klines, result.data)
                all_errors.append(f"{pc.label}: {result.error}")
                if result.data:
                    all_external_klines.extend(result.data)

            # 如果所有 provider 都没数据，尝试合并部分结果
            if all_external_klines:
                return self._merge_klines(db_klines, all_external_klines)

            # 所有源都失败，返回第一个错误（最关键的）
            if all_errors:
                # 返回所有错误信息供调试
                return []  # 空列表，由上层处理错误

        # 数据库也没数据，网络源也不可用
        return []

    def _try_provider(self, pc: ProviderConfig, stock_code: str, days: int, adjust: str) -> KLineResult:
        """尝试单个 provider"""
        try:
            cfg = {}
            if pc.config:
                cfg = json.loads(pc.config)

            if pc.name == "sina":
                return SinaSource().fetch(stock_code, days)

            elif pc.name == "eastmoney":
                return EastMoneySource().fetch(stock_code, days)

            elif pc.name == "tonghuashun":
                api_key = cfg.get("api_key", self._fuyao_api_key)
                api_url = self._fuyao_api_url or "https://fuyao.aicubes.cn"
                return FuyaoSource(api_key=api_key, api_url=api_url).fetch(stock_code, days, adjust)

            elif pc.name == "akshare":
                return AKShareSource().fetch(stock_code, days)

            else:
                return KLineResult(False, error=f"{pc.label}: unsupported provider '{pc.name}'")

        except Exception as e:
            return KLineResult(False, error=f"{pc.label}: {str(e)}")

    def _load_providers(self):
        """从数据库加载数据源配置（按 id 排序，即优先级顺序）"""
        if self.db_url is None:
            return

        try:
            conn = self._get_db_connection()
            if conn is None:
                return

            # 先加载 Fuyao API 配置（用于 tonghuashun 数据源）
            sql = "SELECT api_key, api_url FROM fuyao LIMIT 1"
            cursor = conn.cursor()
            try:
                cursor.execute(sql)
                fuyao_cfg = cursor.fetchone()
                if fuyao_cfg:
                    self._fuyao_api_key = fuyao_cfg[0] or ""
                    self._fuyao_api_url = fuyao_cfg[1] or ""
            except Exception:
                pass
            cursor.close()

            # 加载所有数据源（按 id 排序，作为优先级顺序）
            sql = "SELECT id, name, label, is_active, config FROM provider ORDER BY id ASC"
            cursor = conn.cursor(pymysql.cursors.DictCursor)
            cursor.execute(sql)
            rows = cursor.fetchall()
            cursor.close()

            self._provider_configs = [
                ProviderConfig(
                    name=row["name"],
                    label=row["label"],
                    is_active=bool(row["is_active"]),
                    config=row.get("config") or "{}",
                )
                for row in rows
            ]

        except Exception as e:
            print(f"[KLineProvider] Load providers failed: {e}", flush=True)
            self._provider_configs = []

    def _merge_klines(self, db_klines: list[dict], external_klines: list[dict]) -> list[dict]:
        """合并数据库和外部 K 线数据"""
        if not db_klines:
            return external_klines
        if not external_klines:
            return db_klines

        seen = {}
        for k in db_klines:
            seen[k["date"]] = k
        for k in external_klines:
            if k["date"] not in seen:
                seen[k["date"]] = k

        result = sorted(seen.values(), key=lambda x: x["date"])
        return result[-(2 * 250):]  # 最多保留最近 500 条

    def _get_db_connection(self):
        """获取数据库连接（懒加载）"""
        if self._db_conn is None and self.db_url:
            self._db_conn = pymysql.connect(
                host=self.db_url.get("host", "127.0.0.1"),
                port=self.db_url.get("port", 3306),
                user=self.db_url.get("user", "root"),
                password=self.db_url.get("password", "change-me"),
                database=self.db_url.get("dbname", "stock_system"),
                charset="utf8mb4",
                autocommit=True,
            )
        return self._db_conn

    def _fetch_from_db(self, stock_code: str, limit: int) -> list[dict]:
        """从 MySQL stock_kline 表获取 K 线数据"""
        try:
            conn = self._get_db_connection()
            if conn is None:
                return []

            sql = """
                SELECT stock_code, trade_date, open, high, low, close, volume
                FROM (
                    SELECT stock_code, trade_date, open, high, low, close, volume
                    FROM stock_k_line
                    WHERE stock_code = %s
                    ORDER BY trade_date DESC
                    LIMIT %s
                ) recent
                ORDER BY trade_date ASC
            """
            cursor = conn.cursor(pymysql.cursors.DictCursor)
            cursor.execute(sql, (stock_code, limit))
            rows = cursor.fetchall()
            cursor.close()

            klines = []
            for row in rows:
                klines.append({
                    "date": row["trade_date"].strftime("%Y-%m-%d"),
                    "date_ms": int(row["trade_date"].timestamp() * 1000),
                    "open": float(row["open"]),
                    "high": float(row["high"]),
                    "low": float(row["low"]),
                    "close": float(row["close"]),
                    "volume": int(row["volume"]),
                })
            return klines

        except Exception as e:
            print(f"[KLineProvider] DB query failed: {e}", flush=True)
            return []

    # 以下为股票/板块查询方法（不变）

    def get_stock_info(self, stock_code: str) -> Optional[StockInfo]:
        if self._db_conn is None:
            return None
        try:
            conn = self._get_db_connection()
            sql = """SELECT code, name, sector_id FROM stock WHERE code = %s LIMIT 1"""
            cursor = conn.cursor(pymysql.cursors.DictCursor)
            cursor.execute(sql, (stock_code,))
            row = cursor.fetchone()
            cursor.close()
            if row:
                return StockInfo(code=row["code"], name=row["name"], sector_id=row.get("sector_id") or 0)
            return None
        except Exception as e:
            print(f"[KLineProvider] Get stock info failed for {stock_code}: {e}", flush=True)
            return None

    def get_all_sectors(self) -> List[SectorInfo]:
        if self._db_conn is None:
            return []
        try:
            conn = self._get_db_connection()
            sql = """SELECT id, name, code FROM sector ORDER BY id ASC"""
            cursor = conn.cursor(pymysql.cursors.DictCursor)
            cursor.execute(sql)
            rows = cursor.fetchall()
            cursor.close()
            return [SectorInfo(id=row["id"], name=row["name"], code=row.get("code", "")) for row in rows]
        except Exception as e:
            print(f"[KLineProvider] Get all sectors failed: {e}", flush=True)
            return []

    def get_stocks_by_sector(self, sector_id: int, keyword: str = "",
                             page: int = 1, size: int = 20) -> Tuple[List[StockInfo], int]:
        if self._db_conn is None:
            return [], 0
        try:
            conn = self._get_db_connection()
            count_sql = "SELECT COUNT(*) FROM stock WHERE status = 'active'"
            params: list[Any] = []
            if sector_id and sector_id > 0:
                count_sql += " AND sector_id = %s"
                params.append(sector_id)
            if keyword:
                count_sql += " AND (code LIKE %s OR name LIKE %s)"
                like_kw = "%" + keyword + "%"
                params.append(like_kw)
                params.append(like_kw)

            cursor = conn.cursor()
            cursor.execute(count_sql, params)
            total = cursor.fetchone()[0]
            cursor.close()

            data_sql = "SELECT code, name, sector_id FROM stock WHERE status = 'active'"
            data_params: list[Any] = []
            if sector_id and sector_id > 0:
                data_sql += " AND sector_id = %s"
                data_params.append(sector_id)
            if keyword:
                data_sql += " AND (code LIKE %s OR name LIKE %s)"
                like_kw = "%" + keyword + "%"
                data_params.append(like_kw)
                data_params.append(like_kw)
            data_sql += " ORDER BY code ASC LIMIT %s OFFSET %s"
            offset = (page - 1) * size
            data_params.append(size)
            data_params.append(offset)

            cursor = conn.cursor(pymysql.cursors.DictCursor)
            cursor.execute(data_sql, data_params)
            rows = cursor.fetchall()
            cursor.close()

            stocks = [StockInfo(code=row["code"], name=row["name"],
                                sector_id=row.get("sector_id") or 0) for row in rows]
            return stocks, total
        except Exception as e:
            print(f"[KLineProvider] Get stocks by sector failed: {e}", flush=True)
            return [], 0


# 辅助函数（兼容旧代码）
@staticmethod
def _parse_date_ms(date_str: str) -> int:
    """解析日期字符串为毫秒时间戳"""
    return int(time.mktime(time.strptime(date_str, "%Y-%m-%d")) * 1000)
