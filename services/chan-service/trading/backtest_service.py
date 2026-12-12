"""基于统一行情服务的 Python 策略回测。"""

from typing import Any, Dict, List, Optional

import pandas as pd

from .strategies import get_strategy
from .utils import normalize_stock_code, validate_stock_code


class BacktestService:
    def __init__(self, kline_provider):
        self.kline_provider = kline_provider

    def run(
        self,
        stock_code: str,
        stock_name: str = "",
        days: int = 250,
        hold_days: int = 5,
        strategy_name: str = "golden_needle",
        strategy_config: Optional[Dict[str, Any]] = None,
    ) -> Dict[str, Any]:
        normalized_code = normalize_stock_code(stock_code)
        if not validate_stock_code(normalized_code):
            raise ValueError(f"无效的股票代码：{stock_code}")

        klines = self.kline_provider.get_klines(normalized_code, days, adjust="forward")
        if not klines:
            raise ValueError(f"未获取到 {stock_code} 的日线数据")

        data = pd.DataFrame(klines).rename(columns={"date": "trade_date"})
        data = data.sort_values("trade_date").reset_index(drop=True)

        strategy = get_strategy(strategy_name, strategy_config or {})
        required_count = strategy.get_required_count()
        if len(data) <= required_count + hold_days:
            raise ValueError(
                f"K 线数量不足，至少需要 {required_count + hold_days + 1} 条，当前 {len(data)} 条"
            )

        signals: List[Dict[str, Any]] = []
        start_index = required_count - 1
        end_index = len(data) - hold_days

        for index in range(start_index, end_index):
            historical = data.iloc[: index + 1].copy()
            matches = strategy.check(normalized_code, stock_name or normalized_code, historical)
            if not matches:
                continue

            signal_date = str(data.iloc[index]["trade_date"])
            latest = next(
                (item for item in reversed(matches) if str(item.get("date", "")) == signal_date),
                None,
            )
            if latest is None:
                continue

            buy_price = float(data.iloc[index]["close"])
            sell_row = data.iloc[index + hold_days]
            sell_price = float(sell_row["close"])
            if buy_price <= 0:
                continue

            latest.update({
                "signal_date": signal_date,
                "signal_price": buy_price,
                "sell_date": str(sell_row["trade_date"]),
                "sell_price": sell_price,
                "hold_days": hold_days,
                "return_pct": round((sell_price - buy_price) / buy_price * 100, 2),
            })
            signals.append(latest)

        returns = [item["return_pct"] for item in signals]
        wins = sum(1 for value in returns if value > 0)
        stats = {
            "total_signals": len(signals),
            "win_rate": round(wins / len(signals) * 100, 2) if signals else 0,
            "average_return": round(sum(returns) / len(returns), 2) if returns else 0,
            "max_return": max(returns) if returns else 0,
            "min_return": min(returns) if returns else 0,
        }

        return {
            "stock_code": normalized_code,
            "stock_name": stock_name or normalized_code,
            "strategy_name": strategy_name,
            "hold_days": hold_days,
            "data_start": str(data.iloc[0]["trade_date"]),
            "data_end": str(data.iloc[-1]["trade_date"]),
            "statistics": stats,
            "signals": signals,
        }
