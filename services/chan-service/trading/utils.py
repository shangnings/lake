"""
通用工具模块

提供日志、缓存、重试等通用功能
"""

import logging
import os
import time
import functools
from typing import Any, Callable, Optional
from datetime import datetime


def setup_logger(
    name: str,
    level: int = logging.INFO,
    log_file: Optional[str] = None,
    format_str: Optional[str] = None,
) -> logging.Logger:
    """配置日志记录器

    Args:
        name: 日志记录器名称
        level: 日志级别
        log_file: 日志文件路径，None 则只输出到控制台
        format_str: 日志格式字符串

    Returns:
        配置好的 Logger 实例
    """
    logger = logging.getLogger(name)
    logger.setLevel(level)

    if logger.handlers:
        return logger

    if format_str is None:
        format_str = "%(asctime)s [%(levelname)s] %(name)s: %(message)s"
        if level <= logging.DEBUG:
            format_str = "%(asctime)s [%(levelname)s] %(name)s:%(lineno)d: %(message)s"

    formatter = logging.Formatter(format_str)

    console_handler = logging.StreamHandler()
    console_handler.setLevel(level)
    console_handler.setFormatter(formatter)
    logger.addHandler(console_handler)

    if log_file:
        os.makedirs(os.path.dirname(log_file) or ".", exist_ok=True)
        file_handler = logging.FileHandler(log_file, encoding="utf-8")
        file_handler.setLevel(level)
        file_handler.setFormatter(formatter)
        logger.addHandler(file_handler)

    return logger


def retry_with_backoff(
    max_attempts: int = 3, delay: float = 2.0, backoff: float = 2.0, exceptions: tuple = (Exception,)
) -> Callable:
    """带退避的重试装饰器

    Args:
        max_attempts: 最大重试次数
        delay: 初始延迟秒数
        backoff: 延迟倍增系数
        exceptions: 需要重试的异常类型

    Returns:
        装饰器函数
    """
    def decorator(func: Callable) -> Callable:
        @functools.wraps(func)
        def wrapper(*args, **kwargs):
            current_delay = delay
            last_exception = None

            for attempt in range(1, max_attempts + 1):
                try:
                    return func(*args, **kwargs)
                except exceptions as e:
                    last_exception = e
                    if attempt < max_attempts:
                        logging.getLogger(__name__).warning(
                            f"重试 {attempt}/{max_attempts}，等待 {current_delay:.1f} 秒，错误：{e}"
                        )
                        time.sleep(current_delay)
                        current_delay *= backoff
                    else:
                        logging.getLogger(__name__).error(
                            f"达到最大重试次数 {max_attempts}，失败：{e}"
                        )

            raise last_exception

        return wrapper
    return decorator


class Cache:
    """简单的内存缓存"""

    def __init__(self, max_size: int = 1000, ttl: Optional[int] = None):
        """初始化缓存

        Args:
            max_size: 最大缓存条目数
            ttl: 生存时间（秒），None 表示永不过期
        """
        self._cache = {}
        self._max_size = max_size
        self._ttl = ttl

    def get(self, key: str) -> Optional[Any]:
        """获取缓存值

        Args:
            key: 缓存键

        Returns:
            缓存值，不存在或已过期返回 None
        """
        if key not in self._cache:
            return None

        entry = self._cache[key]
        if self._ttl and (datetime.now().timestamp() - entry["timestamp"]) > self._ttl:
            del self._cache[key]
            return None

        return entry["value"]

    def set(self, key: str, value: Any) -> None:
        """设置缓存值

        Args:
            key: 缓存键
            value: 缓存值
        """
        if len(self._cache) >= self._max_size:
            oldest_key = next(iter(self._cache))
            del self._cache[oldest_key]

        self._cache[key] = {
            "value": value,
            "timestamp": datetime.now().timestamp()
        }

    def clear(self) -> None:
        """清空缓存"""
        self._cache.clear()

    def delete(self, key: str) -> bool:
        """删除缓存

        Args:
            key: 缓存键

        Returns:
            是否删除成功
        """
        if key in self._cache:
            del self._cache[key]
            return True
        return False


def memoize(func: Callable) -> Callable:
    """简单的记忆化装饰器"""
    cache = {}

    @functools.wraps(func)
    def wrapper(*args):
        if args not in cache:
            cache[args] = func(*args)
        return cache[args]

    wrapper.cache = cache
    wrapper.cache_clear = lambda: cache.clear()

    return wrapper


def format_number(num: float, decimals: int = 2) -> str:
    """格式化数字显示

    Args:
        num: 数字
        decimals: 小数位数

    Returns:
        格式化后的字符串
    """
    if num >= 1e9:
        return f"{num / 1e9:.{decimals}f}B"
    elif num >= 1e6:
        return f"{num / 1e6:.{decimals}f}M"
    elif num >= 1e3:
        return f"{num / 1e3:.{decimals}f}K"
    return f"{num:.{decimals}f}"


def validate_stock_code(code: str) -> bool:
    """验证股票代码格式

    Args:
        code: 股票代码

    Returns:
        是否有效
    """
    if not code:
        return False
    valid_suffixes = [".SH", ".SZ", ".BJ", ".HK", ".SS", ".CSI", ".TI"]
    return any(code.upper().endswith(suffix) for suffix in valid_suffixes)


def normalize_stock_code(code: str) -> str:
    """将裸 A 股代码转换为带交易所后缀的代码。"""
    value = code.strip().upper()
    if not value:
        return ""
    if "." in value:
        return value
    if value.startswith("6"):
        return f"{value}.SH"
    if value.startswith(("0", "2", "3")):
        return f"{value}.SZ"
    if value.startswith(("4", "8")):
        return f"{value}.BJ"
    return value


def ensure_dir(path: str) -> str:
    """确保目录存在

    Args:
        path: 目录路径

    Returns:
        目录路径
    """
    os.makedirs(path, exist_ok=True)
    return path


def get_timestamp_str(format_str: str = "%Y%m%d_%H%M%S") -> str:
    """获取时间戳字符串

    Args:
        format_str: 时间格式

    Returns:
        时间戳字符串
    """
    return datetime.now().strftime(format_str)
