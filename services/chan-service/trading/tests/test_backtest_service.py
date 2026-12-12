from datetime import date, timedelta

from trading.backtest_service import BacktestService
from trading.strategies import list_strategies


class FakeKLineProvider:
    def get_klines(self, stock_code, days, adjust="forward"):
        start = date(2026, 1, 1)
        klines = []
        for index in range(30):
            close = 10 + index * 0.1
            volume = 1000 if index % 2 else 100
            klines.append({
                "date": str(start + timedelta(days=index)),
                "date_ms": index,
                "open": close - 0.05,
                "high": close + 0.1,
                "low": close - 0.1,
                "close": close,
                "volume": volume,
            })
        return klines


def test_list_strategies():
    strategies = list_strategies()
    codes = {item["code"] for item in strategies}
    assert codes == {
        "shadow_line",
        "macd_divergence",
        "golden_needle",
        "simple_volume_spike",
    }


def test_backtest_service_returns_signals_and_statistics():
    service = BacktestService(FakeKLineProvider())
    result = service.run(
        stock_code="600000.SH",
        stock_name="浦发银行",
        days=30,
        hold_days=1,
        strategy_name="simple_volume_spike",
        strategy_config={"volume_ratio": 1.2},
    )

    assert result["strategy_name"] == "simple_volume_spike"
    assert result["statistics"]["total_signals"] > 0
    assert len(result["signals"]) == result["statistics"]["total_signals"]
