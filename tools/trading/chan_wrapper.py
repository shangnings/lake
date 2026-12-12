"""
缠论分析包装器 — 使用 chan.py + 同花顺 fuyao 数据源

用法:
  python3 chan_wrapper.py analyze <stock_code> <days> [--adjust forward] [--api-key KEY]

输出: JSON
  { "stock_code", "period", "klines", "bi_list", "zhongshu_list", "bsp_list" }
"""
import sys
import os
import json
import argparse
from datetime import datetime, timedelta

chanpy_path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "chanpy_lib")
if chanpy_path not in sys.path:
    sys.path.insert(0, chanpy_path)

from Common.CEnum import AUTYPE, KL_TYPE
from Common.CTime import CTime
from ChanConfig import CChanConfig
from Chan import CChan


def get_thscode(stock_code: str) -> str:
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


def run_chan_analysis(stock_code: str, days: int = 250, adjust: str = "forward"):
    """运行缠论分析"""
    thscode = get_thscode(stock_code)

    end_dt = datetime.now()
    start_dt = end_dt - timedelta(days=days * 2)

    begin_date = start_dt.strftime("%Y-%m-%d")
    end_date = end_dt.strftime("%Y-%m-%d")

    # 配置
    config = CChanConfig({
        "zs_combine": True,
        "bi_strict": True,
        "bi_fx_check": "strict",
        "bi_end_is_peak": True,
        "seg_algo": "chan",
        "divergence_rate": 0.9,
        "min_zs_cnt": 1,
        "max_bs2_rate": 0.618,
        "bs1_peak": True,
        "macd_algo": "peak",
        "bs_type": "1,2,3a,3b,2s,1p",
        "trigger_step": False,
    })

    # 使用自定义数据源: custom:模块名.类名
    # FuyaoDataSrc 已注册在 chanpy_lib/DataAPI/FuyaoAPI.py
    chan = CChan(
        code=thscode,
        begin_time=begin_date,
        end_time=end_date,
        data_src="custom:FuyaoAPI.FuyaoDataSrc",
        lv_list=[KL_TYPE.K_DAY],
        config=config,
        autype=AUTYPE.QFQ,
    )

    # 提取结果
    lv = chan[0]

    # K 线数据
    klines = []
    for klc in lv.lst:
        for unit in klc.lst:
            t = unit.time
            trade_metrics = unit.trade_info.metric or {}
            klines.append({
                "date": f"{t.year:04}-{t.month:02}-{t.day:02}",
                "date_ms": int(t.ts),
                "open": round(unit.open, 4),
                "high": round(unit.high, 4),
                "low": round(unit.low, 4),
                "close": round(unit.close, 4),
                "volume": int(trade_metrics.get("volume") or 0),
                "turnover": float(trade_metrics.get("turnover") or 0),
            })

    # 笔
    bi_list = []
    for bi in lv.bi_list:
        try:
            begin_klu = bi.get_begin_klu()
            end_klu = bi.get_end_klu()
            bi_list.append({
                "idx": bi.idx,
                "start_idx": begin_klu.idx if begin_klu else 0,
                "end_idx": end_klu.idx if end_klu else 0,
                "start_price": round(bi.get_begin_val(), 4),
                "end_price": round(bi.get_end_val(), 4),
                "dir": "up" if str(bi.dir) == "UP" else "down",
                "is_sure": bi.is_sure,
            })
        except Exception:
            continue

    # 中枢
    zhongshu_list = []
    for zs in lv.zs_list:
        zhongshu_list.append({
            "idx": len(zhongshu_list) + 1,
            "high": round(zs.high, 4),
            "low": round(zs.low, 4),
            "start_idx": zs.begin_bi.idx if zs.begin_bi else 0,
            "end_idx": zs.end_bi.idx if zs.end_bi else 0,
            "bi_count": len(zs.bi_lst) if hasattr(zs, 'bi_lst') else 0,
        })

    # 买卖点
    bsp_list = []
    for bsp in lv.bs_point_lst.bsp_iter():
        try:
            bsp_klu = bsp.klu
            bsp_list.append({
                "idx": len(bsp_list) + 1,
                "type": bsp.type2str() if hasattr(bsp, 'type2str') else str(bsp.type),
                "is_buy": bsp.is_buy,
                "price": round(bsp_klu.high if bsp.is_buy else bsp_klu.low, 4),
                "date": f"{bsp_klu.time.year:04}-{bsp_klu.time.month:02}-{bsp_klu.time.day:02}" if hasattr(bsp_klu, 'time') else "",
                "is_sure": True,
            })
        except Exception:
            continue

    return {
        "stock_code": thscode,
        "period": "day",
        "klines": klines,
        "bi_list": bi_list,
        "zhongshu_list": zhongshu_list,
        "bsp_list": bsp_list,
    }


def main():
    parser = argparse.ArgumentParser(description="缠论分析包装器")
    parser.add_argument("action", choices=["analyze"], help="分析股票")
    parser.add_argument("stock_code", help="A 股代码，如 600519")
    parser.add_argument("days", type=int, default=250, help="分析天数 (默认: 250)")
    parser.add_argument("--adjust", choices=["forward", "none", "backward"], default="forward")
    parser.add_argument("--api-key", default="")

    args = parser.parse_args()

    if args.api_key:
        os.environ["FUYAO_API_KEY"] = args.api_key

    result = run_chan_analysis(
        stock_code=args.stock_code,
        days=args.days,
        adjust=args.adjust,
    )

    print(json.dumps(result, ensure_ascii=False, default=str))


if __name__ == "__main__":
    main()
