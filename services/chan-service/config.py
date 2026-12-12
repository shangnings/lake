"""
缠论服务配置
"""
import os
import yaml
from pathlib import Path


class ChanServiceConfig:
    """缠论服务配置类 — 优先从 config.yaml 读取，环境变量可覆盖所有值"""

    def __init__(self, config_path: str = None):
        # 先尝试从 config.yaml 加载默认值
        self._load_from_config(config_path)

        # 环境变量可覆盖所有配置（优先级更高）
        self.host = os.getenv("CHAN_SERVICE_HOST", self.host)
        self.port = int(os.getenv("CHAN_SERVICE_PORT", str(self.port)))
        self.db_host = os.getenv("DB_HOST", self.db_host)
        self.db_port = int(os.getenv("DB_PORT", str(self.db_port)))
        self.db_user = os.getenv("DB_USER", self.db_user)
        self.db_password = os.getenv("DB_PASSWORD", self.db_password)
        self.db_name = os.getenv("DB_NAME", self.db_name)
        self.api_key = os.getenv("FUYAO_API_KEY", self.api_key)
        self.fuyao_api_url = os.getenv("FUYAO_API_URL", self.fuyao_api_url)
        self.db_fallback_ratio = float(os.getenv("DB_FALLBACK_RATIO", str(self.db_fallback_ratio)))
        self.sector_cache_ttl = int(os.getenv("SECTOR_CACHE_TTL", str(self.sector_cache_ttl)))

    def _load_from_config(self, config_path: str):
        """从 config.yaml 加载配置（与 Go 后端共用）"""
        if config_path is None:
            # 默认查找项目根目录的 config.yaml
            candidate = Path(__file__).parent.parent.parent / "config.yaml"
            if candidate.exists():
                config_path = str(candidate)
            else:
                config_path = "config.yaml"

        if not os.path.exists(config_path):
            print(f"[Config] 配置文件不存在: {config_path}，使用默认值", flush=True)
            self.host = "0.0.0.0"
            self.port = 9081
            self.db_host = "127.0.0.1"
            self.db_port = 3306
            self.db_user = "root"
            self.db_password = "change-me"
            self.db_name = "stock_system"
            self.api_key = ""
            self.fuyao_api_url = "https://fuyao.aicubes.cn"
            self.db_fallback_ratio = 0.8
            self.sector_cache_ttl = 3600
            return

        with open(config_path) as f:
            cfg = yaml.safe_load(f)

        # 数据库配置
        db = cfg.get("database", {})
        self.db_host = db.get("host", "127.0.0.1")
        self.db_port = db.get("port", 3306)
        self.db_user = db.get("user", "root")
        self.db_password = db.get("password", "change-me")
        self.db_name = db.get("dbname", "stock_system")

        # Fuyao API 配置
        fuyao = cfg.get("fuyao", {})
        self.api_key = fuyao.get("api_key", "")
        self.fuyao_api_url = fuyao.get("api_url", "https://fuyao.aicubes.cn")

        # 缠论服务配置（如果 Go 配置中有）
        chan = cfg.get("chan_service", {})
        self.url = chan.get("url", "")
        self.mode = chan.get("mode", "http")

        # 固定默认值
        self.host = "0.0.0.0"
        self.port = 9081
        self.db_fallback_ratio = 0.8
        self.sector_cache_ttl = 3600
