"""
同花顺 fuyao 数据源 — 供 chan.py CChan 的 custom: 机制使用

注册方式: data_src="custom:FuyaoAPI.FuyaoDataSrc"
"""
import sys
import os
import json
from datetime import datetime, timedelta

from Common.CEnum import AUTYPE, KL_TYPE
from Common.CTime import CTime
from DataAPI.CommonStockAPI import CCommonStockApi
from KLine.KLine_Unit import CKLine_Unit

API_BASE = "https://fuyao.aicubes.cn"


def _get_api_key():
    return os.environ.get("FUYAO_API_KEY", "")


def _fetch_kline(thscode, start_ms, end_ms, adjust="forward"):
    api_key = _get_api_key()
    if not api_key:
        return []

    import urllib.request
    import urllib.parse

    params = urllib.parse.urlencode({
        "thscode": thscode,
        "interval": "1d",
        "start": start_ms,
        "end": end_ms,
        "adjust": adjust,
    })
    url = f"{API_BASE}/api/a-share/prices/historical?{params}"

    try:
        req = urllib.request.Request(url, headers={"X-api-key": api_key}, method="GET")
        import ssl
        ssl_context = ssl.create_default_context()
        ssl_context.check_hostname = False
        ssl_context.verify_mode = ssl.CERT_NONE
        with urllib.request.urlopen(req, timeout=30, context=ssl_context) as resp:
            data = json.loads(resp.read().decode("utf-8"))
        if data.get("code") != 0:
            return []
        return data.get("data", {}).get("item", [])
    except Exception:
        return []


def _raw_to_units(raw_items):
    units = []
    for item in raw_items:
        date_ms = item.get("date_ms", 0)
        dt = datetime.fromtimestamp(date_ms / 1000.0)
        t = CTime(dt.year, dt.month, dt.day, 0, 0)
        unit = CKLine_Unit({
            "time_key": t,
            "open": float(item.get("open_price", 0)),
            "close": float(item.get("close_price", 0)),
            "low": float(item.get("low_price", 0)),
            "high": float(item.get("high_price", 0)),
            "volume": float(item.get("volume", 0)),
            "turnover": float(item.get("turnover", 0)),
        })
        units.append(unit)
    return units


class FuyaoDataSrc(CCommonStockApi):
    """同花顺 fuyao 数据源适配器"""

    def __init__(self, code, k_type=KL_TYPE.K_DAY, begin_date=None, end_date=None, autype=AUTYPE.QFQ):
        super().__init__(code, k_type, begin_date, end_date, autype)
        self._units = []

    @classmethod
    def do_init(cls):
        pass

    @classmethod
    def do_close(cls):
        pass

    def get_kl_data(self):
        if self._units:
            for u in self._units:
                yield u
            return

        # 解析代码
        code = self.code
        if "." not in code:
            if code.startswith("6"):
                code = code + ".SH"
            elif code.startswith("0") or code.startswith("3") or code.startswith("2"):
                code = code + ".SZ"
            elif code.startswith("8") or code.startswith("4"):
                code = code + ".BJ"
            else:
                code = code + ".SH"

        # 计算时间范围
        if self.begin_date:
            start_dt = datetime.strptime(self.begin_date, "%Y-%m-%d")
        else:
            start_dt = datetime.now() - timedelta(days=500)
        if self.end_date:
            end_dt = datetime.strptime(self.end_date, "%Y-%m-%d")
        else:
            end_dt = datetime.now()

        start_ms = int(start_dt.timestamp() * 1000)
        end_ms = int(end_dt.timestamp() * 1000)

        raw = _fetch_kline(code, start_ms, end_ms, "forward")
        self._units = _raw_to_units(raw)

        for u in self._units:
            yield u
