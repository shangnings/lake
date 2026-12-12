"""
A 股 K 线形态检测工具

从配置文件读取标的和策略配置，检测 K 线形态
"""

import sys
import os
import json
import logging
import threading
from concurrent.futures import ThreadPoolExecutor, as_completed

script_dir = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, script_dir)
os.chdir(script_dir)

import pandas as pd
from datetime import datetime
import argparse
from typing import List, Optional
from strategies import get_strategy, BaseStrategy
from provider import get_provider, BaseProvider
from config import get_config
from utils import setup_logger, validate_stock_code, format_number, get_timestamp_str


class StocksDetector:
    """A 股 K 线形态检测工具"""

    def __init__(
        self,
        config_path="config.json",
        strategy_names=None,
        provider_name=None,
        log_level="INFO",
    ):
        """初始化检测器

        Args:
            config_path: 配置文件路径
            strategy_names: 指定策略名称列表，None 则使用配置文件中的所有启用的策略
            provider_name: 数据提供者名称，None 则从配置文件读取
            log_level: 日志级别
        """
        self.logger = setup_logger("StocksDetector", level=getattr(logging, log_level.upper()))
        self.config_manager = get_config(config_path)
        self.config = self.config_manager.config
        self.provider_name = provider_name or self.config.get("detector", {}).get(
            "provider", "tickflow"
        )
        self.provider = self._init_provider()
        self.all_stocks = {}
        self.strategies = self._init_strategies(strategy_names)
        self._data_cache = {}

    def _init_provider(self):
        """初始化数据提供者"""
        provider_config = self.config_manager.get_provider_config(self.provider_name)
        return get_provider(self.provider_name, provider_config)

    def init_all_stocks(self):
        """初始化全部股票列表（只读取文件，失败则报错）"""
        stocks_all_path = "stocks_all.json"

        if not os.path.exists(stocks_all_path):
            print(f"[ERROR] 股票列表文件不存在：{stocks_all_path}")
            print("请先运行：python3 stocks_loader.py")
            sys.exit(1)

        try:
            with open(stocks_all_path, "r", encoding="utf-8") as f:
                stocks_dict = json.load(f)

            if not stocks_dict:
                print(f"[ERROR] 股票列表文件为空：{stocks_all_path}")
                print("请运行：python3 stocks_loader.py 刷新股票列表")
                sys.exit(1)

            print(f"从 {stocks_all_path} 加载 {len(stocks_dict)} 只股票")
            self.all_stocks = stocks_dict
        except json.JSONDecodeError as e:
            print(f"[ERROR] 股票列表文件格式错误：{e}")
            sys.exit(1)
        except Exception as e:
            print(f"[ERROR] 读取 {stocks_all_path} 失败：{e}")
            sys.exit(1)

    def get_stock_data(self, stock_code, kline_level="1d"):
        """获取股票历史 K 线数据（已废弃，由策略自己获取数据）"""
        pass

    def _init_strategies(self, strategy_names: list = None) -> list:
        """初始化策略列表，并设置 TickFlow 实例和股票名称映射

        Args:
            strategy_names: 指定策略名称列表，None 则使用配置文件中的所有启用的策略

        Returns:
            list: 策略实例列表
        """
        strategies = []
        strategies_config = self.config.get("detector", {}).get("strategies", {})

        if strategy_names:
            for name in strategy_names:
                strategy_config = strategies_config.get(name, {})
                try:
                    strategy = get_strategy(name, strategy_config)
                    if strategy.validate_config():
                        strategies.append(strategy)
                        print(
                            f"使用策略：{strategy.get_name()} - {strategy.get_description()}"
                        )
                except ValueError as e:
                    print(f"[WARN] {e}")
        else:
            for name, strategy_config in strategies_config.items():
                if strategy_config.get("enabled", True):
                    try:
                        strategy = get_strategy(name, strategy_config)
                        if strategy.validate_config():
                            strategies.append(strategy)
                            print(
                                f"启用策略：{strategy.get_name()} - {strategy.get_description()}"
                            )
                    except ValueError as e:
                        print(f"[WARN] {e}")

        if not strategies:
            print("[WARN] 未配置任何策略，将使用默认的长下影线策略")
            strategy = get_strategy(
                "shadow_line", {"shadow_ratio": 1.0, "volume_ratio": 1.0}
            )
            strategies.append(strategy)

        return strategies

    def check_stock(self, stock_code):
        """检测单个股票的 K 线形态（一次获取数据，多策略复用）"""
        stock_name = self.all_stocks.get(stock_code, "未知")

        max_count = max(strategy.get_required_count() for strategy in self.strategies)
        df = self.get_stock_kline_data(stock_code, max_count)

        all_results = []

        for strategy in self.strategies:
            results = strategy.check(stock_code, stock_name, df)
            all_results.extend(results)

        return all_results

    def get_stock_kline_data(self, stock_code: str, count: int):
        """获取股票 K 线数据（带缓存）"""
        cache_key = f"{stock_code}_{count}"
        if cache_key in self._data_cache:
            self.logger.debug(f"使用缓存数据：{stock_code}")
            return self._data_cache[cache_key]

        kline_level = self.config.get("detector", {}).get("kline_level", "daily")
        
        if not validate_stock_code(stock_code):
            self.logger.warning(f"无效的股票代码格式：{stock_code}")
            return None

        try:
            df = self.provider.get_kline_history(
                symbol=stock_code, period=kline_level, count=count
            )
            if df is not None and not df.empty:
                self._data_cache[cache_key] = df
            return df
        except Exception as e:
            self.logger.error(f"获取 {stock_code} 数据失败：{e}")
            return None

    def _get_exchange_from_symbol(self, symbol: str) -> str:
        """从股票代码获取交易所"""
        if symbol.endswith(".SH"):
            return "SH"
        elif symbol.endswith(".SZ"):
            return "SZ"
        elif symbol.endswith(".HK"):
            return "HK"
        return ""

    def _filter_by_exchange(
        self, stock_list: List[str], exchanges: List[str]
    ) -> List[str]:
        """按交易所过滤股票列表"""
        if not exchanges:
            return stock_list

        filtered = []
        for stock in stock_list:
            if self._get_exchange_from_symbol(stock) in exchanges:
                filtered.append(stock)

        exchange_names = ",".join(exchanges)
        print(f"交易所 [{exchange_names}]: {len(filtered)}/{len(stock_list)}")
        return filtered

    def get_stock_list(self, cli_exchanges: List[str] = None) -> List[str]:
        """获取待检测的股票列表"""
        # 确定候选池
        if self.config.get("detector", {}).get("poll_all", False):
            if not self.all_stocks:
                print("获取全部股票标的失败")
                return []
            candidate = list(self.all_stocks.keys())
            print(f"候选池：{len(candidate)} 只")
        else:
            target_stocks = self.config.get("detector", {}).get("target_stocks", [])
            if isinstance(target_stocks, list) and target_stocks:
                candidate = target_stocks
            elif isinstance(target_stocks, dict) and target_stocks:
                candidate = list(target_stocks.keys())
            else:
                print("请配置 target_stocks 或设置 poll_all=true")
                return []
            print(f"候选池：{len(candidate)} 只")

        # 确定过滤条件：命令行 > 配置文件 > 不过滤
        filter_exchanges = cli_exchanges or self.config.get("detector", {}).get(
            "exchange_filter", []
        )

        # 应用过滤
        return self._filter_by_exchange(candidate, filter_exchanges)

    def run(
        self, output_path=None, cli_exchanges: List[str] = None, max_workers: int = 1
    ):
        """执行检测

        Args:
            output_path: 输出文件路径
            cli_exchanges: 命令行交易所过滤
            max_workers: 最大线程数 (1-5)
        """
        stock_list = self.get_stock_list(cli_exchanges)
        self.logger.info(f"最终：{len(stock_list)} 只")

        if not stock_list:
            self.logger.warning("股票列表为空")
            return []

        self.logger.info(f"\n开始检测...")
        self.logger.info(f"K 线：{self.config['detector']['kline_level']}")
        self.logger.info(f"策略数：{len(self.strategies)}")
        self.logger.info(f"检测标的：{len(stock_list)} 只")
        self.logger.info(f"线程数：{max_workers}")

        all_results = []
        stock_match_count = {}
        start_time = datetime.now()

        if max_workers > 1:
            all_results, stock_match_count = self._run_parallel(stock_list, max_workers)
        else:
            all_results, stock_match_count = self._run_serial(stock_list)

        end_time = datetime.now()
        duration = (end_time - start_time).total_seconds()
        self.logger.info(f"\n检测完成，耗时：{duration:.2f} 秒")

        unique_stocks = len(stock_match_count)
        strategy_names = [s.get_name() for s in self.strategies]
        strategy_desc = ", ".join(strategy_names)
        self.logger.info(f"共发现 {unique_stocks} 只股票符合 [{strategy_desc}] 条件")
        self.logger.info(f"共触发 {len(all_results)} 次匹配")

        if all_results:
            all_results = self._sort_results(all_results)
            self._print_results(all_results)
            self._save_results(all_results, output_path)
        else:
            self.logger.info("\n未检测到符合条件的标的")

        return all_results

    def _run_serial(self, stock_list: List[str]):
        """串行执行检测"""
        all_results = []
        stock_match_count = {}

        for i, stock_code in enumerate(stock_list, 1):
            stock_name = self.all_stocks.get(stock_code, "未知")
            self.logger.info(f"[{i}/{len(stock_list)}] 检测{stock_code} {stock_name}...")

            results = self.check_stock(stock_code)
            all_results.extend(results)

            if results:
                match_count = len(results)
                stock_match_count[stock_code] = match_count
                self.logger.info(f"  ✓ 符合 {match_count} 个策略")

        return all_results, stock_match_count

    def _run_parallel(self, stock_list: List[str], max_workers: int):
        """并行执行检测"""
        all_results = []
        stock_match_count = {}
        lock = threading.Lock()
        total = len(stock_list)

        def process_batch(stocks: List[str], batch_num: int):
            """处理一批股票"""
            local_results = []
            local_match_count = {}

            for i, stock_code in enumerate(stocks, 1):
                stock_name = self.all_stocks.get(stock_code, "未知")
                self.logger.info(
                    f"[线程 {batch_num}] [{i}/{len(stocks)}] 检测{stock_code} {stock_name}..."
                )

                results = self.check_stock(stock_code)
                local_results.extend(results)

                if results:
                    match_count = len(results)
                    local_match_count[stock_code] = match_count
                    self.logger.info(f"  ✓ 符合 {match_count} 个策略")

            with lock:
                all_results.extend(local_results)
                stock_match_count.update(local_match_count)

        batch_size = min(200, (total + max_workers - 1) // max_workers)
        batches = [stock_list[i : i + batch_size] for i in range(0, total, batch_size)]
        actual_workers = min(len(batches), max_workers)

        self.logger.info(
            f"分 {len(batches)} 批，每批最多 {batch_size} 只，使用 {actual_workers} 个线程"
        )

        with ThreadPoolExecutor(max_workers=actual_workers) as executor:
            futures = []
            for idx, batch in enumerate(batches[:actual_workers], 1):
                future = executor.submit(process_batch, batch, idx)
                futures.append(future)

            for future in as_completed(futures):
                try:
                    future.result()
                except Exception as e:
                    self.logger.error(f"[错误] 线程执行失败：{e}")

        self._data_cache.clear()
        return all_results, stock_match_count

    def _sort_results(self, results: list) -> list:
        """按 spike_ratio 从大到小排序"""

        def get_spike_ratio(result):
            strategy_name = result.get("strategy", "")
            if strategy_name == "simple_volume_spike" and "spike_ratio" in result:
                return result["spike_ratio"]
            return 0

        return sorted(results, key=get_spike_ratio, reverse=True)

    def _print_results(self, results: list):
        """打印简化结果（按股票分组，显示所有匹配策略）"""
        from collections import defaultdict
        
        stock_results = defaultdict(list)
        for result in results:
            key = (result['code'], result['name'])
            stock_results[key].append(result)
        
        for (code, name), stock_result_list in stock_results.items():
            strategy_outputs = []
            for result in stock_result_list:
                strategy = result.get('strategy', '')
                if strategy == 'shadow_line':
                    strategy_outputs.append(f"长下影线 (下影：{result.get('shadow_ratio', 0):.2f}, 量比：{result.get('volume_ratio', 0):.2f})")
                elif strategy == 'macd_divergence':
                    strategy_outputs.append(f"MACD 底背离 (DIF: {result.get('dif', 0):.4f}, 强度：{result.get('divergence_strength', 0):.4f})")
                elif strategy == 'golden_needle':
                    strategy_outputs.append(f"金针探底 (影身比：{result.get('shadow_to_body_ratio', 0):.2f}, 量比：{result.get('volume_ratio', 0):.2f})")
                elif strategy == 'simple_volume_spike':
                    strategy_outputs.append(f"放量 (量比：{result.get('spike_ratio', 0):.2f})")
            
            print(f"{code} {name} | {'; '.join(strategy_outputs)}")

    def _save_results(self, results: list, output_path: str = None):
        """保存简化结果到 result 目录，JSON 和 Excel 格式"""
        import os
        from utils import ensure_dir

        result_dir = ensure_dir("result")

        timestamp = get_timestamp_str()
        kline_level = self.config.get("detector", {}).get("kline_level", "daily")

        strategy_names = set(r.get("strategy", "unknown") for r in results)
        strategy_str = "_".join(sorted(strategy_names))

        base_filename = f"{strategy_str}_{kline_level}_{timestamp}"

        simplified_results = self._simplify_results(results)

        json_path = os.path.join(result_dir, f"{base_filename}.json")
        with open(json_path, "w", encoding="utf-8") as f:
            json.dump(simplified_results, f, ensure_ascii=False, indent=2)
        self.logger.info(f"\n结果已保存到：{json_path}")

        excel_path = os.path.join(result_dir, f"{base_filename}.xlsx")
        try:
            df = pd.DataFrame(simplified_results)
            df.to_excel(excel_path, index=False, engine="openpyxl")
            self.logger.info(f"Excel 结果已保存到：{excel_path}")
        except Exception as e:
            self.logger.error(f"保存 Excel 失败：{e}")

    def _simplify_results(self, results: list) -> list:
        """简化结果，只保留 code、股票名和各策略主要指标"""
        simplified = []
        for result in results:
            simple_result = {
                "code": result["code"],
                "name": result["name"],
                "strategy": result.get("strategy", "N/A"),
                "date": result.get("date", "N/A"),
            }

            strategy = result.get("strategy", "")
            if strategy == "shadow_line":
                simple_result.update({
                    "shadow_ratio": round(result.get("shadow_ratio", 0), 4),
                    "volume_ratio": round(result.get("volume_ratio", 0), 2),
                })
            elif strategy == "macd_divergence":
                simple_result.update({
                    "dif": round(result.get("dif", 0), 4),
                    "dea": round(result.get("dea", 0), 4),
                    "divergence_strength": round(result.get("divergence_strength", 0), 4),
                    "price_change_ratio": round(result.get("price_change_ratio", 2), 2),
                })
            elif strategy == "golden_needle":
                simple_result.update({
                    "shadow_to_body_ratio": round(result.get("shadow_to_body_ratio", 0), 2),
                    "volume_ratio": round(result.get("volume_ratio", 0), 2),
                })
            elif strategy == "simple_volume_spike":
                simple_result.update({
                    "spike_ratio": round(result.get("spike_ratio", 0), 2),
                })

            simplified.append(simple_result)
        return simplified


def list_strategies():
    from strategies import get_strategy, __all__ as strategies_all
    import strategies

    print("\n=== 可用策略列表 ===")

    strategy_classes = [
        ("shadow_line", "ShadowLineStrategy", "长下影线 + 放量形态"),
        ("macd_divergence", "MACDDivergenceStrategy", "MACD 底背离形态"),
        ("golden_needle", "GoldenNeedleStrategy", "金针探底形态"),
    ]

    for name, class_name, description in strategy_classes:
        print(f"\n策略名：{name}")
        print(f"类名：{class_name}")
        print(f"描述：{description}")

        try:
            strategy = get_strategy(name, {})
            if hasattr(strategy, "config"):
                config = strategy.config
                if name == "shadow_line":
                    print(
                        f"配置项：min_shadow_ratio, max_upper_shadow_ratio, max_body_ratio, volume_ratio, volume_ma_days"
                    )
                elif name == "macd_divergence":
                    print(
                        f"配置项：fast_period, slow_period, signal_period, lookback_days"
                    )
                elif name == "golden_needle":
                    print(
                        f"配置项：min_shadow_to_body_ratio, max_body_ratio, volume_ratio, volume_ma_days, lookback_days"
                    )
        except Exception as e:
            print(f"获取配置信息失败：{e}")

    print("\n==================\n")


def parse_args():
    parser = argparse.ArgumentParser(
        description="A 股 K 线形态检测工具（支持多 provider）"
    )
    parser.add_argument(
        "-c", "--config", type=str, default="config.json", help="配置文件路径"
    )
    parser.add_argument("-o", "--output", type=str, default=None, help="输出文件路径")
    parser.add_argument(
        "-s",
        "--strategy",
        type=str,
        default=None,
        help="指定策略名称，用英文逗号分割（例如：shadow_line,macd_divergence）",
    )
    parser.add_argument(
        "-l", "--list-strategies", action="store_true", help="列出所有可用策略"
    )
    parser.add_argument(
        "-p",
        "--provider",
        type=str,
        default=None,
        help="数据提供者名称（tickflow, snowball），未指定则从配置文件读取",
    )
    parser.add_argument(
        "-e",
        "--exchange",
        type=str,
        default=None,
        help="交易所过滤（SH=上证，SZ=深证，HK=港股，逗号分隔，例如：SH,SZ）",
    )
    parser.add_argument(
        "-w",
        "--workers",
        type=int,
        default=1,
        help="线程数 (1-5, 默认 1)",
    )

    return parser.parse_args()


def main():
    args = parse_args()

    if args.list_strategies:
        list_strategies()
        return

    # 处理 strategy 参数
    strategy_list = None
    if args.strategy:
        strategy_list = [s.strip() for s in args.strategy.split(",") if s.strip()]

    # 处理 exchange 参数
    cli_exchanges = None
    if args.exchange:
        cli_exchanges = [e.strip() for e in args.exchange.split(",") if e.strip()]

    # 处理 workers 参数
    max_workers = args.workers
    if max_workers < 1 or max_workers > 5:
        print("[错误] 线程数必须在 1-5 之间，使用默认值 1")
        max_workers = 1

    detector = StocksDetector(args.config, strategy_list, args.provider)
    detector.init_all_stocks()
    detector.run(args.output, cli_exchanges, max_workers)


if __name__ == "__main__":
    main()
