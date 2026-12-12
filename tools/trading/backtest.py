"""
回测测试脚本 - 支持多策略、多标的配置化回测

功能：
1. 从配置文件读取标的和策略配置
2. 支持多个策略和多个标的组合回测
3. 生成结果保存到 dated 子目录
"""

import sys
import os
import json
import argparse
from datetime import datetime
import time
import logging

script_dir = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(script_dir))
os.chdir(script_dir)

import pandas as pd
import numpy as np
from strategies import get_strategy
from config import get_config, load_config
from provider import get_provider
from utils import setup_logger, ensure_dir, validate_stock_code


retry_with_backoff = None


class BacktestEngine:
    """回测引擎"""

    def __init__(
        self,
        stock_code,
        stock_name,
        total_days=100,
        backtest_days=80,
        provider_name="tickflow",
        provider_config=None,
        hold_days=5,
        strategy_name="golden_needle",
        log_level="INFO",
    ):
        self.logger = setup_logger("BacktestEngine", level=getattr(logging, log_level.upper()))
        self.stock_code = stock_code
        self.stock_name = stock_name
        self.total_days = total_days
        self.backtest_days = backtest_days
        self.provider = get_provider(provider_name, provider_config)
        self.data = None
        self.results = []
        self.hold_days = hold_days
        self.strategy_name = strategy_name

    def fetch_and_save_data(self, output_path="backtest_data_600988.json"):
        """获取并保存数据"""
        self.logger.info(f"\n{'=' * 60}")
        self.logger.info(f"步骤 1: 获取数据")
        self.logger.info(f"{'=' * 60}")
        self.logger.info(f"股票代码：{self.stock_code} {self.stock_name}")
        self.logger.info(f"获取天数：{self.total_days}")

        if not validate_stock_code(self.stock_code):
            self.logger.error(f"无效的股票代码：{self.stock_code}")
            return False

        try:
            df = self.provider.get_kline_history(
                symbol=self.stock_code,
                period="day",
                count=self.total_days,
            )

            if df is None or df.empty:
                self.logger.error("获取数据失败")
                return False

            data_list = []
            for i, row in df.iterrows():
                data_list.append(
                    {
                        "date": str(row["date"]),
                        "open": float(row["open"]),
                        "high": float(row["high"]),
                        "low": float(row["low"]),
                        "close": float(row["close"]),
                        "volume": int(row["volume"]),
                    }
                )

            with open(output_path, "w", encoding="utf-8") as f:
                json.dump(data_list, f, ensure_ascii=False, indent=2)

            self.logger.info(f"成功获取 {len(df)} 条数据")
            self.logger.info(f"数据范围：{data_list[-1]['date']} 至 {data_list[0]['date']}")
            self.logger.info(f"数据已保存到：{output_path}")

            self.data = pd.DataFrame(data_list)
            return True

        except Exception as e:
            self.logger.error(f"获取数据失败：{e}")
            return False

    def run_backtest(self, strategy_config, output_dir=None, strategy_name=None):
        """运行回测（兼容旧接口）"""
        if self.data is None:
            self.logger.error("请先获取数据")
            return False

        self.logger.info(f"\n{'=' * 60}")
        self.logger.info(f"步骤 2: 运行回测")
        self.logger.info(f"{'=' * 60}")

        required_count = max(
            strategy_config.get("volume_ma_days", 5)
            + strategy_config.get("lookback_days", 9)
            + 10,
            20,
        )
        start_index = max(0, self.total_days - self.backtest_days - required_count + 1)

        strategy_name = strategy_name or self.strategy_name
        self.logger.info(f"策略：{strategy_name}")
        self.logger.info(f"策略参数：{strategy_config}")
        self.logger.info(f"需要历史数据：{required_count} 天")
        self.logger.info(f"回测起始索引：{start_index} (第 {self.total_days - start_index} 天)")
        self.logger.info(f"持有天数：{self.hold_days} 天")

        signals = []
        test_days = 0

        for i in range(start_index, len(self.data) - 1):
            historical_df = self.data.iloc[: i + 1].copy()
            test_days += 1

            signal = self._check_single_day(historical_df, i, strategy_config)

            if signal:
                updated_signal = self._calculate_signal_return(
                    i, signal, self.hold_days
                )
                if updated_signal:
                    signals.append(updated_signal)

        self.logger.info(f"\n回测完成，共测试 {test_days} 天")
        self.logger.info(f"共发现 {len(signals)} 个交易信号（含持有期收益）")

        if output_dir:
            output_dir = ensure_dir(output_dir)
            results_path = os.path.join(output_dir, f"results_{strategy_name}.json")
            with open(results_path, "w", encoding="utf-8") as f:
                json.dump(signals, f, ensure_ascii=False, indent=2)
            self.logger.info(f"结果已保存到：{results_path}")

        self.results = signals
        return signals

    def _check_single_day(self, historical_df, current_idx, strategy_config):
        """检查单个日期是否符合策略条件"""
        strategy = get_strategy("golden_needle", strategy_config)

        stock_code = self.stock_code
        stock_name = self.stock_name

        results = strategy.check(stock_code, stock_name, historical_df)

        if results:
            signal = results[0]
            signal["signal_date"] = str(historical_df.iloc[current_idx]["date"])
            signal["signal_price"] = float(historical_df.iloc[current_idx]["close"])
            return signal

        return None

    def _calculate_signal_return(self, signal_idx, signal, hold_days):
        """计算信号持有 hold_days 后的收益率"""
        signal_date = signal["signal_date"]
        buy_price = signal["signal_price"]
        buy_idx = signal_idx

        if buy_idx + hold_days >= len(self.data):
            return None

        sell_date = str(self.data.iloc[buy_idx + hold_days]["date"])
        sell_price = float(self.data.iloc[buy_idx + hold_days]["close"])

        return_pct = (sell_price - buy_price) / buy_price * 100

        signal["sell_date"] = sell_date
        signal["sell_price"] = sell_price
        signal["return_pct"] = round(return_pct, 2)
        signal["hold_days"] = hold_days

        return signal

    def print_statistics(self, strategy_name="golden_needle"):
        """打印统计信息"""
        if not self.results:
            self.logger.info("\n[信息] 无交易信号，无法计算统计信息")
            return

        signals = self.results
        total_signals = len(signals)
        profitable_signals = sum(1 for s in signals if s.get("return_pct", 0) > 0)
        win_rate = profitable_signals / total_signals * 100 if total_signals > 0 else 0

        returns = [s.get("return_pct", 0) for s in signals]
        avg_return = sum(returns) / len(returns) if returns else 0
        max_return = max(returns) if returns else 0
        min_return = min(returns) if returns else 0

        self.logger.info(f"\n{'=' * 60}")
        self.logger.info(f"回测统计 - {strategy_name}")
        self.logger.info(f"{'=' * 60}")
        self.logger.info(f"总信号数：{total_signals}")
        self.logger.info(f"胜率：{win_rate:.2f}% ({profitable_signals}/{total_signals})")
        self.logger.info(f"平均收益率：{avg_return:.2f}%")
        self.logger.info(f"最大收益率：{max_return:.2f}%")
        self.logger.info(f"最小收益率：{min_return:.2f}%")

        self.logger.info(f"\n{'=' * 60}")
        self.logger.info(f"交易明细")
        self.logger.info(f"{'=' * 60}")
        self.logger.info(
            f"{'序号':<5} {'买入日期':<12} {'买入价':>10} {'卖出日期':<12} {'卖出价':>10} {'收益率':>12} {'结果':<8}"
        )
        self.logger.info("-" * 70)

        for idx, signal in enumerate(signals, 1):
            date_bought = signal.get("signal_date", "N/A")
            price_bought = signal.get("signal_price", 0)
            date_sold = signal.get("sell_date", "N/A")
            price_sold = signal.get("sell_price", 0)
            ret = signal.get("return_pct", 0)
            result = "盈利" if ret > 0 else ("持平" if ret == 0 else "亏损")
            sign = "+" if ret > 0 else ""
            self.logger.info(
                f"{idx:<5} {date_bought:<12} {price_bought:>10.2f} {date_sold:<12} {price_sold:>10.2f} {sign}{ret:>11.2f}% {result:<8}"
            )

        self.logger.info(f"\n{'=' * 60}")
        self.logger.info(f"持有期：{self.hold_days} 天")
        self.logger.info(f"{'=' * 60}")

    def run_full_backtest(self, strategy_configs=None):
        """运行完整回测流程

        Args:
            strategy_configs: 策略配置列表，格式：[{"name": "...", "config": {...}}, ...]
        """
        if strategy_configs is None:
            strategy_configs = [{"name": "golden_needle", "config": {}}]

        results = {}

        for sc in strategy_configs:
            strategy_name = sc["name"]
            strategy_config = sc["config"]

            signals = self.run_backtest(strategy_config, strategy_name=strategy_name)
            results[strategy_name] = signals

        return results


def load_config(config_path="config.json"):
    """加载配置文件"""
    try:
        with open(config_path, "r", encoding="utf-8") as f:
            return json.load(f)
    except Exception as e:
        print(f"[ERROR] 加载配置文件失败：{e}")
        return {}


def parse_args():
    parser = argparse.ArgumentParser(description="回测测试脚本")
    parser.add_argument(
        "-c", "--config", type=str, default="config.json", help="配置文件路径"
    )
    parser.add_argument(
        "-s",
        "--stock",
        type=str,
        default=None,
        help="股票代码（命令行参数优先，否则使用 config.json 中的 target_stocks[0]）",
    )
    parser.add_argument(
        "-n",
        "--name",
        type=str,
        default=None,
        help="股票名称（命令行参数优先，否则使用 config.json 中的 stock_names[0]）",
    )
    parser.add_argument(
        "-S",
        "--strategy",
        type=str,
        default=None,
        help="策略名称（命令行参数优先，否则使用 config.json 中的 backtest.strategy_name）",
    )

    return parser.parse_args()


def main():
    args = parse_args()

    config = load_config(args.config)

    # 从 config.json 读取配置，命令行参数优先
    stock_code = args.stock or config.get("detector", {}).get("target_stocks", [""])[0]
    stock_name = (
        args.name or config.get("detector", {}).get("target_stock_names", [""])[0]
    )
    total_days = config.get("backtest", {}).get("total_days")
    backtest_days = config.get("backtest", {}).get("backtest_days")
    provider_name = config.get("backtest", {}).get("provider")
    hold_days = config.get("backtest", {}).get("hold_days")
    output_dir = config.get("backtest", {}).get("output_dir")
    strategy_name = args.strategy or config.get("backtest", {}).get("strategy_name")
    provider_config = config.get("providers", {}).get(provider_name, {})

    logger = setup_logger("backtest")
    logger.info(f"\n{'=' * 60}")
    logger.info("回测配置")
    logger.info(f"{'=' * 60}")
    logger.info(f"股票代码：{stock_code}")
    logger.info(f"股票名称：{stock_name}")
    logger.info(f"总天数：{total_days}")
    logger.info(f"回测天数：{backtest_days}")
    logger.info(f"数据提供者：{provider_name}")
    logger.info(f"持有天数：{hold_days}")
    logger.info(f"策略名称：{strategy_name}")

    engine = BacktestEngine(
        stock_code=stock_code,
        stock_name=stock_name,
        total_days=total_days,
        backtest_days=backtest_days,
        provider_name=provider_name,
        provider_config=provider_config,
        hold_days=hold_days,
        strategy_name=strategy_name,
    )

    success = engine.fetch_and_save_data()

    if not success:
        logger.error("回测失败，数据获取失败")
        return

    strategy_config = (
        config.get("detector", {}).get("strategies", {}).get(strategy_name, {})
    )

    engine.run_backtest(
        strategy_config,
        output_dir=output_dir,
        strategy_name=strategy_name,
    )

    engine.print_statistics(strategy_name)


if __name__ == "__main__":
    main()
