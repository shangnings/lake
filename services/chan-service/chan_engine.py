"""
缠论计算引擎 — 封装现有 chan_wrapper.py 的缠论计算逻辑

关键改动：不再依赖 CChan 构造函数自动从网络获取数据。
改为通过 trigger_load() 手动注入 K 线数据，然后计算缠论结构。
"""
import sys
import os
from datetime import datetime

# Patch typing_extensions.Self into typing.Self for Python < 3.11
try:
    from typing import Self  # Python 3.11+
except ImportError:
    from typing_extensions import Self  # type: ignore
    import typing
    typing.Self = Self  # type: ignore

# 确保 chanpy_lib 在路径中（位于 lake/tools/trading/chanpy_lib）
chanpy_path = os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "tools", "trading", "chanpy_lib")
if chanpy_path not in sys.path:
    sys.path.insert(0, chanpy_path)

from Common.CEnum import AUTYPE, KL_TYPE, DATA_SRC
from Common.CTime import CTime
from ChanConfig import CChanConfig
from Chan import CChan


class ChanEngine:
    """缠论计算引擎"""

    def __init__(self):
        # 关键：设置 trigger_step=True 让构造函数不自动加载网络数据
        self._config = CChanConfig({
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
            "trigger_step": True,  # 关键：跳过构造函数中的网络加载
        })

    def analyze(self, thscode: str, klines: list[dict]) -> dict:
        """
        执行缠论计算

        通过 trigger_load() 手动注入 K 线数据，避免依赖网络数据源。

        Args:
            thscode: 同花顺格式股票代码，如 "600519.SH"
            klines: K 线数据列表（字典数组），格式: [{date, date_ms, open, high, low, close, volume}]

        Returns:
            缠论分析结果 JSON
        """
        if not klines or len(klines) < 5:
            raise ValueError(f"Need at least 5 klines, got {len(klines) if klines else 0}")

        # 构建 CKLine_Unit 所需的字典（data_field 格式）
        from Common.CEnum import DATA_FIELD
        from KLine.KLine_Unit import CKLine_Unit

        # 构建 K 线单元列表
        klu_list = []
        for k in klines:
            date_parts = k["date"].split("-")
            ct = CTime(
                year=int(date_parts[0]),
                month=int(date_parts[1]),
                day=int(date_parts[2]),
                hour=0,
                minute=0,
            )

            klu_dict = {
                DATA_FIELD.FIELD_TIME: ct,
                DATA_FIELD.FIELD_OPEN: float(k["open"]),
                DATA_FIELD.FIELD_HIGH: float(k["high"]),
                DATA_FIELD.FIELD_LOW: float(k["low"]),
                DATA_FIELD.FIELD_CLOSE: float(k["close"]),
            }
            # 可选字段
            if "volume" in k:
                klu_dict[DATA_FIELD.FIELD_VOLUME] = float(k["volume"])
            if "turnover" in k:
                klu_dict[DATA_FIELD.FIELD_TURNOVER] = float(k["turnover"])

            klu = CKLine_Unit(klu_dict)
            klu.kl_type = KL_TYPE.K_DAY
            klu_list.append(klu)

        # 创建 CChan 实例（trigger_step=True 跳过构造函数中的网络加载）
        chan = CChan(
            code=thscode,
            begin_time=klines[0]["date"],
            end_time=klines[-1]["date"],
            data_src=DATA_SRC.CSV,  # 不会用到，因为 trigger_step=True
            lv_list=[KL_TYPE.K_DAY],
            config=self._config,
            autype=AUTYPE.QFQ,
        )

        # 通过 trigger_load 手动注入 K 线数据（手动计算）
        chan.trigger_load({KL_TYPE.K_DAY: klu_list})

        lv = chan[0]

        # K 线数据（从 chanpy 重新格式化）
        klines_out = []
        for klc in lv.lst:
            for unit in klc.lst:
                t = unit.time
                trade_metrics = unit.trade_info.metric or {}
                klines_out.append({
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
                    "date": f"{bsp_klu.time.year:04}-{bsp_klu.time.month:02}-{bsp_klu.time.day:02}"
                        if hasattr(bsp_klu, 'time') else "",
                    "is_sure": True,
                })
            except Exception:
                continue

        return {
            "stock_code": thscode,
            "period": "day",
            "klines": klines_out,
            "bi_list": bi_list,
            "zhongshu_list": zhongshu_list,
            "bsp_list": bsp_list,
        }
