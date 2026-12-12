"""
AKShare K线数据获取工具

从AKShare获取A股K线数据，输出JSON供Go调用。
用法: python3 akshare_kline.py <stock_code> <days>

输出格式: JSON数组，每根K线 [timestamp_ms, open, high, low, close, volume]
"""
import sys
import json
import time
from datetime import datetime, timedelta

try:
    import akshare as ak
except ImportError:
    print(json.dumps({"error": "akshare not installed, run: pip install akshare"}))
    sys.exit(1)


def fetch_kline(stock_code: str, days: int) -> list:
    """获取K线数据，返回Go兼容格式"""
    # 确定交易所前缀
    code = stock_code.strip()
    if code.endswith(".SH"):
        symbol = code
    elif code.endswith(".SZ"):
        symbol = code
    elif code.startswith("6") or code.startswith("68"):
        symbol = code + ".SH"
    elif code.startswith("0") or code.startswith("3") or code.startswith("2"):
        symbol = code + ".SZ"
    else:
        symbol = code + ".SH"

    # 计算日期范围
    end_date = datetime.now()
    start_date = end_date - timedelta(days=days * 2)  # 多取一些覆盖非交易日

    try:
        df = ak.stock_zh_a_hist(
            symbol=symbol,
            period="daily",
            start_date=start_date.strftime("%Y%m%d"),
            end_date=end_date.strftime("%Y%m%d"),
            adjust="qfq",
        )
    except Exception as e:
        # 带后缀失败时尝试不带后缀
        try:
            df = ak.stock_zh_a_hist(
                symbol=code,
                period="daily",
                start_date=start_date.strftime("%Y%m%d"),
                end_date=end_date.strftime("%Y%m%d"),
                adjust="qfq",
            )
        except Exception as e2:
            return [{"error": f"akshare failed: {e2}"}]

    if df is None or df.empty:
        return [{"error": f"no data for {stock_code}"}]

    # 转换格式
    results = []
    for _, row in df.iterrows():
        try:
            trade_date = row["日期"]
            if hasattr(trade_date, "strftime"):
                ts = int(trade_date.timestamp() * 1000)
            else:
                dt = datetime.strptime(str(trade_date), "%Y-%m-%d")
                ts = int(dt.timestamp() * 1000)

            results.append([
                ts,
                float(row["开盘"]),
                float(row["最高"]),
                float(row["最低"]),
                float(row["收盘"]),
                int(row["成交量"]),
            ])
        except (KeyError, ValueError) as e:
            continue

    # AKShare最近的在前面，反转使旧→新
    results.reverse()

    # 只返回需要的数量
    if len(results) > days * 2:
        results = results[-days*2:]

    return results


if __name__ == "__main__":
    if len(sys.argv) < 3:
        print(json.dumps({"error": "usage: python3 akshare_kline.py <code> <days>"}))
        sys.exit(1)

    code = sys.argv[1]
    days = int(sys.argv[2])

    result = fetch_kline(code, days)
    print(json.dumps(result))
