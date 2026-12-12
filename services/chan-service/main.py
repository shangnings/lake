"""
缠论服务入口 — FastAPI 应用
"""
from api import app
from config import ChanServiceConfig

if __name__ == "__main__":
    import uvicorn

    # 从 config.yaml 加载配置（自动查找项目根目录的 config.yaml）
    config = ChanServiceConfig()
    uvicorn.run(
        "api:app",
        host=config.host,
        port=config.port,
        reload=False,
        log_level="info",
    )
