"""
单元测试模块

运行所有测试：python -m pytest tests/
运行单个测试：python -m pytest tests/test_strategies.py -v
"""

import pytest
import pandas as pd
import numpy as np
from datetime import datetime
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from strategies import get_strategy
from strategies.base import BaseStrategy
from provider import get_provider
from utils import Cache, validate_stock_code, format_number, retry_with_backoff


class TestShadowLineStrategy:
    """测试长下影线策略"""

    @pytest.fixture
    def sample_data(self):
        """生成示例 K 线数据"""
        dates = pd.date_range(start="2024-01-01", periods=30, freq="D")
        data = {
            "date": dates,
            "open": np.random.uniform(10, 20, 30),
            "high": np.random.uniform(20, 25, 30),
            "low": np.random.uniform(8, 12, 30),
            "close": np.random.uniform(15, 22, 30),
            "volume": np.random.randint(1000, 5000, 30),
        }
        return pd.DataFrame(data)

    def test_strategy_creation(self):
        """测试策略创建"""
        strategy = get_strategy("shadow_line", {"shadow_ratio": 0.5})
        assert strategy is not None
        assert strategy.get_name() == "shadow_line"

    def test_required_count(self):
        """测试所需数据量"""
        strategy = get_strategy("shadow_line", {})
        count = strategy.get_required_count()
        assert count > 0
        assert isinstance(count, int)

    def test_check_with_data(self, sample_data):
        """测试数据检测"""
        strategy = get_strategy(
            "shadow_line",
            {
                "shadow_ratio": 0.5,
                "max_upper_shadow_ratio": 0.3,
                "max_body_ratio": 0.5,
            },
        )
        results = strategy.check("600000.SH", "测试股票", sample_data)
        assert isinstance(results, list)


class TestMACDDivergenceStrategy:
    """测试 MACD 底背离策略"""

    @pytest.fixture
    def sample_data(self):
        """生成示例 K 线数据"""
        dates = pd.date_range(start="2024-01-01", periods=50, freq="D")
        data = {
            "date": dates,
            "open": np.random.uniform(10, 20, 50),
            "high": np.random.uniform(20, 25, 50),
            "low": np.random.uniform(8, 12, 50),
            "close": np.random.uniform(15, 22, 50),
            "volume": np.random.randint(1000, 5000, 50),
        }
        return pd.DataFrame(data)

    def test_strategy_creation(self):
        """测试策略创建"""
        strategy = get_strategy("macd_divergence", {"lookback_days": 10})
        assert strategy is not None
        assert strategy.get_name() == "macd_divergence"

    def test_validate_config(self):
        """测试配置验证"""
        strategy = get_strategy("macd_divergence", {"fast_period": 12, "slow_period": 26})
        assert strategy.validate_config() == True

        invalid_strategy = get_strategy(
            "macd_divergence", {"fast_period": 30, "slow_period": 26}
        )
        assert invalid_strategy.validate_config() == False

    def test_required_count(self):
        """测试所需数据量"""
        strategy = get_strategy("macd_divergence", {"lookback_days": 10})
        count = strategy.get_required_count()
        assert count >= 46


class TestGoldenNeedleStrategy:
    """测试金针探底策略"""

    def test_strategy_creation(self):
        """测试策略创建"""
        strategy = get_strategy("golden_needle", {})
        assert strategy is not None
        assert strategy.get_name() == "golden_needle"


class TestSimpleVolumeSpikeStrategy:
    """测试简单放量策略"""

    def test_strategy_creation(self):
        """测试策略创建"""
        strategy = get_strategy("simple_volume_spike", {"volume_ratio": 3})
        assert strategy is not None
        assert strategy.get_name() == "simple_volume_spike"


class TestCache:
    """测试缓存功能"""

    def test_cache_set_get(self):
        """测试缓存设置和获取"""
        cache = Cache(max_size=10)
        cache.set("key1", "value1")
        assert cache.get("key1") == "value1"

    def test_cache_miss(self):
        """测试缓存未命中"""
        cache = Cache()
        assert cache.get("nonexistent") is None

    def test_cache_max_size(self):
        """测试缓存大小限制"""
        cache = Cache(max_size=3)
        cache.set("key1", "value1")
        cache.set("key2", "value2")
        cache.set("key3", "value3")
        cache.set("key4", "value4")
        assert len(cache._cache) == 3

    def test_cache_clear(self):
        """测试清空缓存"""
        cache = Cache()
        cache.set("key1", "value1")
        cache.clear()
        assert cache.get("key1") is None

    def test_cache_delete(self):
        """测试删除缓存"""
        cache = Cache()
        cache.set("key1", "value1")
        assert cache.delete("key1") == True
        assert cache.get("key1") is None
        assert cache.delete("key1") == False


class TestValidateStockCode:
    """测试股票代码验证"""

    def test_valid_codes(self):
        """测试有效代码"""
        assert validate_stock_code("600000.SH") == True
        assert validate_stock_code("000001.SZ") == True
        assert validate_stock_code("00700.HK") == True

    def test_invalid_codes(self):
        """测试无效代码"""
        assert validate_stock_code("") == False
        assert validate_stock_code("600000") == False
        assert validate_stock_code("INVALID") == False


class TestFormatNumber:
    """测试数字格式化"""

    def test_small_numbers(self):
        """测试小数字"""
        assert format_number(123.456) == "123.46"
        assert format_number(1234.567) == "1.23K"

    def test_large_numbers(self):
        """测试大数字"""
        assert format_number(1234567) == "1.23M"
        assert format_number(1234567890) == "1.23B"

    def test_custom_decimals(self):
        """测试自定义小数位"""
        assert format_number(1234.567, decimals=3) == "1.235K"


class TestRetryWithBackoff:
    """测试重试装饰器"""

    def test_successful_function(self):
        """测试成功函数"""

        @retry_with_backoff(max_attempts=3, delay=0.1)
        def success_func():
            return "success"

        assert success_func() == "success"

    def test_retry_on_failure(self):
        """测试失败重试"""
        attempts = [0]

        @retry_with_backoff(max_attempts=3, delay=0.1)
        def fail_then_succeed():
            attempts[0] += 1
            if attempts[0] < 3:
                raise ValueError("Temporary error")
            return "success"

        assert fail_then_succeed() == "success"
        assert attempts[0] == 3


class TestBaseStrategy:
    """测试策略基类"""

    def test_abstract_methods(self):
        """测试抽象方法"""
        with pytest.raises(TypeError):
            BaseStrategy()


if __name__ == "__main__":
    pytest.main([__file__, "-v"])
