"""
缠论中枢可视化脚本
使用 snowball_provider 获取港股小鹏集团 K 线数据，并用缠论理论画出中枢
"""

import sys
import os
import argparse
from datetime import datetime

script_dir = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, script_dir)

import pandas as pd
import numpy as np
import matplotlib.pyplot as plt
import matplotlib.patches as mpatches
from matplotlib.gridspec import GridSpec
import matplotlib.font_manager as fm

# 设置中文字体
plt.rcParams["font.sans-serif"] = ["SimHei", "Microsoft YaHei", "WenQuanYi Micro Hei"]
plt.rcParams["axes.unicode_minus"] = False
from provider import get_provider


class ChanDetector:
    """缠论检测器"""

    def __init__(self, config=None):
        """初始化缠论检测器

        Args:
            config: 配置字典
        """
        self.config = config or {}
        self.fractal_length = self.config.get("fractal_length", 3)  # 分型 K 线数量
        self.zhongshu_min_length = self.config.get(
            "zhongshu_min_length", 3
        )  # 中枢最小 K 线数
        self.merge_threshold = self.config.get("merge_threshold", 0)  # 中枢合并阈值

    def detect_fractals(self, df):
        """检测顶分型和底分型

        Args:
            df: K 线 DataFrame

        Returns:
            tuple: (顶分型列表，底分型列表)
        """
        top_fractals = []
        bottom_fractals = []

        for i in range(self.fractal_length - 1, len(df)):
            window = df.iloc[i - self.fractal_length + 1 : i + 1]
            mid_idx = i - self.fractal_length + 1

            high_vals = window["high"].values
            low_vals = window["low"].values

            # 顶分型：中间 K 线高点最高，低点也最高
            if (
                high_vals[1] > high_vals[0]
                and high_vals[1] > high_vals[2]
                and low_vals[1] > low_vals[0]
                and low_vals[1] > low_vals[2]
            ):
                top_fractals.append(
                    {
                        "index": mid_idx,
                        "date": window.iloc[1]["date"],
                        "high": high_vals[1],
                        "low": low_vals[1],
                        "close": window.iloc[1]["close"],
                        "open": window.iloc[1]["open"],
                    }
                )

            # 底分型：中间 K 线低点最低，高点也最低
            elif (
                low_vals[1] < low_vals[0]
                and low_vals[1] < low_vals[2]
                and high_vals[1] < high_vals[0]
                and high_vals[1] < high_vals[2]
            ):
                bottom_fractals.append(
                    {
                        "index": mid_idx,
                        "date": window.iloc[1]["date"],
                        "high": high_vals[1],
                        "low": low_vals[1],
                        "close": window.iloc[1]["close"],
                        "open": window.iloc[1]["open"],
                    }
                )

        return top_fractals, bottom_fractals

    def identify_bi(self, df, top_fractals, bottom_fractals):
        """识别笔 (Bi)

        Args:
            df: K 线 DataFrame
            top_fractals: 顶分型列表
            bottom_fractals: 底分型列表

        Returns:
            list: 笔列表，每个笔包含 start 和 end
        """
        bi_list = []
        fractal_points = []

        for tf in top_fractals:
            fractal_points.append((tf["index"], tf["high"], "top"))
        for bf in bottom_fractals:
            fractal_points.append((bf["index"], bf["low"], "bottom"))

        fractal_points.sort(key=lambda x: x[0])

        if len(fractal_points) < 2:
            return bi_list

        start_idx = 0
        start_type = fractal_points[0][2]

        for i in range(1, len(fractal_points)):
            curr_idx, curr_price, curr_type = fractal_points[i]

            if curr_type != start_type:
                bi_list.append(
                    {
                        "start_index": fractal_points[start_idx][0],
                        "start_price": fractal_points[start_idx][1],
                        "start_type": fractal_points[start_idx][2],
                        "end_index": curr_idx,
                        "end_price": curr_price,
                        "end_type": curr_type,
                    }
                )
                start_idx = i
                start_type = curr_type

        return bi_list

    def identify_zhongshu(self, df, bi_list):
        """识别中枢

        Args:
            df: K 线 DataFrame
            bi_list: 笔列表

        Returns:
            list: 中枢列表，每个中枢包含 high, low, start_index, end_index
        """
        zhongshu_list = []

        if len(bi_list) < 3:
            return zhongshu_list

        i = 0
        while i < len(bi_list) - 2:
            bi1 = bi_list[i]
            bi2 = bi_list[i + 1]
            bi3 = bi_list[i + 2]

            bi1_range = (bi1["start_price"], bi1["end_price"])
            bi2_range = (bi2["start_price"], bi2["end_price"])
            bi3_range = (bi3["start_price"], bi3["end_price"])

            overlap_12 = (
                max(bi1_range[0], bi2_range[0]),
                min(bi1_range[1], bi2_range[1]),
            )
            overlap_23 = (
                max(bi2_range[0], bi3_range[0]),
                min(bi2_range[1], bi3_range[1]),
            )

            if overlap_12[0] < overlap_12[1] and overlap_23[0] < overlap_23[1]:
                if overlap_12[0] < overlap_23[1] and overlap_23[0] < overlap_12[1]:
                    zhongshu_high = max(
                        overlap_12[1],
                        overlap_23[1],
                        bi2["start_price"],
                        bi2["end_price"],
                    )
                    zhongshu_low = min(
                        overlap_12[0],
                        overlap_23[0],
                        bi2["start_price"],
                        bi2["end_price"],
                    )

                    start_idx = bi1["start_index"]
                    end_idx = bi3["end_index"]

                    zhongshu_list.append(
                        {
                            "high": zhongshu_high,
                            "low": zhongshu_low,
                            "start_index": start_idx,
                            "end_index": end_idx,
                            "bi_count": 3,
                        }
                    )

                    i += 3
                    continue

            i += 1

        zhongshu_list = self._merge_zhongshu(zhongshu_list, df)

        return zhongshu_list

    def _merge_zhongshu(self, zhongshu_list, df):
        """合并相邻中枢"""
        if len(zhongshu_list) < 2:
            return zhongshu_list

        merged = [zhongshu_list[0]]

        for zs in zhongshu_list[1:]:
            last_zs = merged[-1]

            last_zs_range = (last_zs["low"], last_zs["high"])
            curr_zs_range = (zs["low"], zs["high"])

            overlap = (
                max(last_zs_range[0], curr_zs_range[0]),
                min(last_zs_range[1], curr_zs_range[1]),
            )

            if overlap[0] < overlap[1]:
                merged[-1] = {
                    "high": max(last_zs["high"], zs["high"]),
                    "low": min(last_zs["low"], zs["low"]),
                    "start_index": last_zs["start_index"],
                    "end_index": zs["end_index"],
                    "bi_count": last_zs["bi_count"] + zs["bi_count"],
                }
            else:
                merged.append(zs)

        return merged

    def detect(self, df):
        """检测 K 线数据中的缠论结构

        Args:
            df: K 线 DataFrame

        Returns:
            dict: 检测结果
        """
        top_fractals, bottom_fractals = self.detect_fractals(df)
        bi_list = self.identify_bi(df, top_fractals, bottom_fractals)
        zhongshu_list = self.identify_zhongshu(df, bi_list)

        return {
            "top_fractals": top_fractals,
            "bottom_fractals": bottom_fractals,
            "bi_list": bi_list,
            "zhongshu_list": zhongshu_list,
        }


class ChanVisualizer:
    """缠论可视化器"""

    def __init__(self, figsize=(14, 10), dpi=150):
        self.figsize = figsize
        self.dpi = dpi

    def plot(self, df, results, output_path="chan_result.png", symbol="9868.HK"):
        """绘制缠论中枢图

        Args:
            df: K 线 DataFrame
            results: 检测结果
            output_path: 输出路径
            symbol: 股票代码
        """
        fig = plt.figure(figsize=self.figsize, dpi=self.dpi)
        gs = GridSpec(2, 1, height_ratios=[4, 1], hspace=0.1)

        ax_main = fig.add_subplot(gs[0])
        ax_volume = fig.add_subplot(gs[1], sharex=ax_main)

        # 绘制 K 线
        self._plot_candlesticks(ax_main, df)

        # 绘制中枢
        self._plot_zhongshu(ax_main, df, results["zhongshu_list"])

        # 绘制顶底分型
        self._plot_fractals(
            ax_main, results["top_fractals"], results["bottom_fractals"]
        )

        # 绘制笔
        self._plot_bi(ax_main, df, results["bi_list"])

        # 设置主图标签
        ax_main.set_ylabel("价格", fontsize=12)
        ax_main.set_title(f"缠论中枢可视化 - {symbol}", fontsize=14, fontweight="bold")
        ax_main.grid(True, alpha=0.3)
        ax_main.set_ylim(df["low"].min() * 0.95, df["high"].max() * 1.05)

        # 绘制成交量
        self._plot_volume(ax_volume, df)

        # 设置 X 轴标签
        ax_volume.set_xlabel("日期", fontsize=12)
        ax_volume.set_ylabel("成交量", fontsize=12)

        # 添加图例
        self._add_legend(ax_main)

        # 保存图像
        plt.tight_layout()
        plt.savefig(output_path, bbox_inches="tight", dpi=self.dpi)
        print(f"图表已保存到：{output_path}")
        plt.close()

    def _plot_candlesticks(self, ax, df):
        """绘制 K 线蜡烛图"""
        dates = pd.to_datetime(df["date"])
        ax_date = np.arange(len(df))

        candle_width = 0.6

        for i in range(len(df)):
            open_price = df.iloc[i]["open"]
            close_price = df.iloc[i]["close"]
            high_price = df.iloc[i]["high"]
            low_price = df.iloc[i]["low"]

            color = "#ef233c" if close_price >= open_price else "#26a69a"

            # 绘制影线
            ax.plot(
                [ax_date[i], ax_date[i]],
                [low_price, high_price],
                color=color,
                linewidth=1,
            )

            # 绘制实体
            body_top = max(open_price, close_price)
            body_bottom = min(open_price, close_price)
            rect = mpatches.Rectangle(
                (ax_date[i] - candle_width / 2, body_bottom),
                candle_width,
                body_top - body_bottom,
                facecolor=color,
                edgecolor=color,
            )
            ax.add_patch(rect)

    def _plot_zhongshu(self, ax, df, zhongshu_list):
        """绘制中枢矩形"""
        colors = ["#ff9800", "#2196f3", "#9c27b0", "#00bcd4", "#ff5722"]

        for idx, zs in enumerate(zhongshu_list):
            color = colors[idx % len(colors)]

            rect = mpatches.Rectangle(
                (zs["start_index"], zs["low"]),
                zs["end_index"] - zs["start_index"],
                zs["high"] - zs["low"],
                facecolor=color,
                edgecolor=color,
                alpha=0.4,
                linewidth=2,
                linestyle="--",
            )
            ax.add_patch(rect)

            ax.text(
                (zs["start_index"] + zs["end_index"]) / 2,
                (zs["high"] + zs["low"]) / 2,
                f"中枢{idx + 1}",
                ha="center",
                va="center",
                fontsize=9,
                fontweight="bold",
                color="white",
                bbox=dict(facecolor=color, alpha=0.7, boxstyle="round,pad=0.3"),
            )

    def _plot_fractals(self, ax, top_fractals, bottom_fractals):
        """绘制顶底分型"""
        for tf in top_fractals:
            ax.plot(
                tf["index"],
                tf["high"],
                "rv",
                markersize=10,
                label="顶分型" if tf == top_fractals[0] else "",
            )
            ax.text(
                tf["index"],
                tf["high"] * 1.02,
                tf["date"],
                ha="center",
                fontsize=8,
                color="#ef233c",
                fontweight="bold",
            )

        for bf in bottom_fractals:
            ax.plot(
                bf["index"],
                bf["low"],
                "^",
                markersize=10,
                label="底分型" if bf == bottom_fractals[0] else "",
            )
            ax.text(
                bf["index"],
                bf["low"] * 0.98,
                bf["date"],
                ha="center",
                fontsize=8,
                color="#26a69a",
                fontweight="bold",
            )

    def _plot_bi(self, ax, df, bi_list):
        """绘制笔"""
        for bi in bi_list:
            start_idx = bi["start_index"]
            end_idx = bi["end_index"]

            if end_idx >= len(df):
                continue

            start_price = bi["start_price"]
            end_price = bi["end_price"]

            color = "#000000" if bi["end_type"] == "top" else "#ffffff"
            linestyle = "-" if bi["end_type"] == "top" else "--"

            ax.plot(
                [start_idx, end_idx],
                [start_price, end_price],
                color=color,
                linewidth=1.5,
                linestyle=linestyle,
                alpha=0.7,
            )

    def _plot_volume(self, ax, df):
        """绘制成交量"""
        dates = pd.to_datetime(df["date"])
        ax_date = np.arange(len(df))
        candle_width = 0.6

        for i in range(len(df)):
            open_price = df.iloc[i]["open"]
            close_price = df.iloc[i]["close"]
            volume = df.iloc[i]["volume"]

            color = "#ef233c" if close_price >= open_price else "#26a69a"

            rect = mpatches.Rectangle(
                (ax_date[i] - candle_width / 2, 0),
                candle_width,
                volume,
                facecolor=color,
                edgecolor=color,
            )
            ax.add_patch(rect)

        ax.set_xlim(ax.get_xlim())

    def _add_legend(self, ax):
        """添加图例"""
        from matplotlib.lines import Line2D

        legend_elements = [
            mpatches.Patch(facecolor="#ef233c", edgecolor="#ef233c", label="阳线"),
            mpatches.Patch(facecolor="#26a69a", edgecolor="#26a69a", label="阴线"),
            mpatches.Patch(
                facecolor="#ff9800",
                edgecolor="#ff9800",
                linestyle="--",
                alpha=0.4,
                label="中枢",
            ),
            Line2D(
                [0],
                [0],
                marker="v",
                color="w",
                markerfacecolor="red",
                markersize=10,
                linestyle="None",
                label="顶分型",
            ),
            Line2D(
                [0],
                [0],
                marker="^",
                color="w",
                markerfacecolor="green",
                markersize=10,
                linestyle="None",
                label="底分型",
            ),
        ]
        ax.legend(handles=legend_elements, loc="upper left", fontsize=9)


def get_xpeng_data(provider, count=200, use_hk=True):
    """获取小鹏集团 K 线数据

    Args:
        provider: 数据提供者
        count: 获取天数
        use_hk: 是否优先尝试港股

    Returns:
        DataFrame: K 线数据
    """
    if use_hk:
        # 港股小鹏集团代码
        xpeng_hk_symbols = ["9868.HK", "HK9868", "09868", "9868"]
        print("正在获取港股小鹏集团 (9868.HK) 数据...")

        df = None
        for symbol in xpeng_hk_symbols:
            print(f"尝试代码：{symbol}")
            df = provider.get_kline_history(
                symbol=symbol, period="day", count=count, as_dataframe=True
            )

            if df is not None and not df.empty:
                print(f"✓ 成功获取港股数据 {len(df)} 条")
                print(f"数据范围：{df.iloc[-1]['date']} 至 {df.iloc[0]['date']}")
                return df, "9868.HK"
            else:
                print(f"  ✗ 无数据")

    # 备选：美股小鹏集团代码
    xpeng_us_symbols = ["XPEV", "XPEV.US"]
    print("\n尝试获取美股小鹏集团 (XPEV) 数据...")

    for symbol in xpeng_us_symbols:
        print(f"尝试代码：{symbol}")
        df = provider.get_kline_history(
            symbol=symbol, period="day", count=count, as_dataframe=True
        )

        if df is not None and not df.empty:
            print(f"✓ 成功获取美股数据 {len(df)} 条")
            print(f"数据范围：{df.iloc[-1]['date']} 至 {df.iloc[0]['date']}")
            return df, "XPEV"
        else:
            print(f"  ✗ 无数据")

    print("[ERROR] 获取小鹏集团数据失败，所有代码格式均无效")
    return None, None


def main():
    parser = argparse.ArgumentParser(description="缠论中枢可视化脚本")
    parser.add_argument(
        "-c", "--config", type=str, default="config.json", help="配置文件路径"
    )
    parser.add_argument(
        "-o", "--output", type=str, default="chan_result_9868.png", help="输出图像路径"
    )
    parser.add_argument("-d", "--days", type=int, default=200, help="获取 K 线天数")
    parser.add_argument(
        "-p",
        "--provider",
        type=str,
        default="akshare",
        help="数据提供者 (akshare, snowball)",
    )

    args = parser.parse_args()

    print(f"\n{'=' * 60}")
    print("缠论中枢可视化 - 小鹏集团")
    print(f"{'=' * 60}")
    print(f"输出文件：{args.output}")
    print(f"获取天数：{args.days}")
    print(f"数据提供者：{args.provider}")

    config_manager = get_config(args.config)
    provider_config = config_manager.get_provider_config(args.provider)
    provider = get_provider(args.provider, provider_config)

    df, symbol_used = get_xpeng_data(
        provider, args.days, use_hk=(args.provider != "akshare")
    )

    if df is None:
        print("程序终止")
        return

    print("\n正在进行缠论分析...")
    detector = ChanDetector()
    results = detector.detect(df)

    print(f"检测到 {len(results['zhongshu_list'])} 个中枢")
    print(f"检测到 {len(results['top_fractals'])} 个顶分型")
    print(f"检测到 {len(results['bottom_fractals'])} 个底分型")

    print("\n中枢详情:")
    for i, zs in enumerate(results["zhongshu_list"], 1):
        start_date = df.iloc[zs["start_index"]]["date"]
        end_date = df.iloc[zs["end_index"]]["date"]
        print(
            f"  中枢{i}: [{start_date}, {end_date}], 范围 [{zs['low']:.2f}, {zs['high']:.2f}]"
        )

    print("\n正在生成图表...")
    visualizer = ChanVisualizer()
    visualizer.plot(df, results, args.output, symbol_used)

    print(f"\n{'=' * 60}")
    print("分析完成!")
    print(f"{'=' * 60}")


def get_config(config_path="config.json"):
    """加载配置管理器"""
    from config import get_config as load_config

    return load_config(config_path)


if __name__ == "__main__":
    main()
