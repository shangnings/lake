"""
缠论服务启动包装器 — 添加 typing_extensions.Self 补丁（兼容 Python 3.10）
然后启动 FastAPI 服务。
"""
import sys
import os

# 确保 chanpy_lib 在路径中
chanpy_path = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "chanpy_lib")
if chanpy_path not in sys.path:
    sys.path.insert(0, chanpy_path)

# Patch typing_extensions.Self for chanpy (Python 3.10 兼容)
from typing_extensions import Self
import typing
typing.Self = Self  # type: ignore

# 启动 FastAPI 服务
from api import app
from config import ChanServiceConfig

config = ChanServiceConfig()
import uvicorn
uvicorn.run("api:app", host=config.host, port=config.port, reload=False, log_level="info")
