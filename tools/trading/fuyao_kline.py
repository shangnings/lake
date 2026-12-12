"""
同花顺 fuyao API K 线数据获取工具

用法: python3 fuyao_kline.py <stock_code> <days> [--adjust forward|none|backward] [--api-key KEY]

输出格式: JSON 数组，每根 K 线:
  { "date": "YYYY-MM-DD", "open": float, "high": float, "low": float, "close": float, "volume": int }

注意: 只支持日K (1d)
"""
import sys
import json
import time
import os
import argparse
from datetime import datetime, timedelta

API_BASE = "https://fuyao.aicubes.cn"


def get_api_key():
    """从环境变量或参数获取 API Key"""
    return os.environ.get("FUYAO_API_KEY", "")


def fetch_historical_kline(thscode: str, start_ms: int, end_ms: int, adjust: str = "forward", api_key: str = "") -> list:
    """
    获取单只标的的历史 K 线

    Args:
        thscode: 同花顺代码，如 "600519.SH", "000001.SZ"
        start_ms: 起始时间毫秒时间戳
        end_ms: 结束时间毫秒时间戳
        adjust: 复权方式 forward / none / backward
        api_key: API Key

    Returns:
        标准化 K 线列表
    """
    if not api_key:
        return [{"error": "API key is required"}]

    url = f"{API_BASE}/api/a-share/prices/historical"
    params = {
        "thscode": thscode,
        "interval": "1d",
        "start": start_ms,
        "end": end_ms,
        "adjust": adjust,
    }

    headers = {"X-api-key": api_key}

    import urllib.request
    import urllib.parse

    query = urllib.parse.urlencode(params)
    full_url = f"{url}?{query}"

    req = urllib.request.Request(full_url, headers=headers, method="GET")

    # macOS SSL 证书修复
    import ssl
    ssl_context = ssl.create_default_context()
    ssl_context.check_hostname = False
    ssl_context.verify_mode = ssl.CERT_NONE

    try:
        with urllib.request.urlopen(req, timeout=30, context=ssl_context) as resp:
            data = json.loads(resp.read().decode("utf-8"))

        if data.get("code") != 0:
            return [{"error": f"fuyao API error: {data.get('message', 'unknown')}"}]

        items = data.get("data", {}).get("item", [])
        if not items:
            return []

        # 转换为标准化格式
        results = []
        for item in items:
            date_ms = item.get("date_ms", 0)
            dt = datetime.fromtimestamp(date_ms / 1000.0)
            results.append({
                "date": dt.strftime("%Y-%m-%d"),
                "date_ms": date_ms,
                "open": float(item.get("open_price", 0)),
                "high": float(item.get("high_price", 0)),
                "low": float(item.get("low_price", 0)),
                "close": float(item.get("close_price", 0)),
                "volume": int(item.get("volume", 0)),
                "turnover": float(item.get("turnover", 0)),
            })

        # 按时间升序排列
        results.sort(key=lambda x: x["date_ms"])
        return results

    except Exception as e:
        return [{"error": f"request failed: {str(e)}"}]


def get_thscode(stock_code: str) -> str:
    """
    将 A 股代码转换为同花顺 thscode 格式

    Args:
        stock_code: 如 "600519" 或 "600519.SH"

    Returns:
        thscode: 如 "600519.SH"
    """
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


def fetch_kline(stock_code: str, days: int, adjust: str = "forward", api_key: str = "") -> list:
    """
    获取 K 线数据（自动处理 thscode 转换和时间范围）

    Args:
        stock_code: A 股代码，如 "600519"
        days: 需要多少天的数据
        adjust: 复权方式
        api_key: API Key

    Returns:
        标准化 K 线列表
    """
    thscode = get_thscode(stock_code)

    # 计算时间范围（多取一些覆盖非交易日）
    end_dt = datetime.now()
    start_dt = end_dt - timedelta(days=days * 2)

    start_ms = int(start_dt.timestamp() * 1000)
    end_ms = int(end_dt.timestamp() * 1000)

    return fetch_historical_kline(thscode, start_ms, end_ms, adjust, api_key)


def fetch_kline_json(stock_code: str, days: int, adjust: str = "forward", api_key: str = ""):
    """
    获取 K 线并输出 JSON 到 stdout

    用于 Go 进程调用 Python 脚本时获取数据
    """
    result = fetch_kline(stock_code, days, adjust, api_key)

    output = {
        "stock_code": get_thscode(stock_code),
        "period": "day",
        "klines": result,
    }
    print(json.dumps(output, ensure_ascii=False))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="同花顺 fuyao K 线获取工具")
    parser.add_argument("stock_code", help="A 股代码，如 600519")
    parser.add_argument("days", type=int, help="获取天数")
    parser.add_argument("--adjust", choices=["forward", "none", "backward"], default="forward",
                        help="复权方式 (默认: forward)")
    parser.add_argument("--api-key", default="", help="API Key (也可通过 FUYAO_API_KEY 环境变量设置)")

    args = parser.parse_args()

    api_key = args.api_key or get_api_key()
    fetch_kline_json(args.stock_code, args.days, args.adjust, api_key)
