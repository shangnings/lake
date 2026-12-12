# Chan Service 启动指南

`chan-service` 现在统一承载 Python 行情适配、缠论分析、策略筛选和回测。Go API 只通过 HTTP 调用本服务，不要求宿主机安装 Python。

## Docker Compose

```bash
cp .env.example .env
# 设置 MYSQL_PASSWORD、MYSQL_ROOT_PASSWORD 和 FUYAO_API_KEY
docker compose up -d --build
```

服务只在 Docker 内部网络监听 `9081`。开发模式会公开 `LAKE_CHAN_PORT`。

## 本地启动

```bash
python3 -m venv services/chan-service/.venv
source services/chan-service/.venv/bin/activate
pip install -r services/chan-service/requirements.txt
python3 services/chan-service/main.py
```

服务支持根目录 `config.yaml`，并可使用以下环境变量覆盖：

| 环境变量 | 说明 |
|---|---|
| `CHAN_SERVICE_HOST` | 监听地址，默认 `0.0.0.0` |
| `CHAN_SERVICE_PORT` | 监听端口，默认 `9081` |
| `DB_HOST` / `DB_PORT` | MySQL 地址和端口 |
| `DB_USER` / `DB_PASSWORD` / `DB_NAME` | MySQL 连接信息 |
| `FUYAO_API_KEY` / `FUYAO_API_URL` | 同花顺系行情服务 |
| `DB_FALLBACK_RATIO` | 数据库 K 线充足率阈值 |

## HTTP API

| 接口 | 方法 | 说明 |
|---|---|---|
| `/health` | GET | 健康检查 |
| `/api/kline/{stock_code}` | GET | 统一日线行情，数据库优先并自动回退 |
| `/api/kline/akshare/{stock_code}` | GET | AKShare 日线 |
| `/api/chan/analyze` | GET | 缠论笔、中枢和买卖点 |
| `/api/screening/strategies` | GET | Python 策略目录 |
| `/api/screening/tasks/{task_id}/run` | POST | 执行数据库形态筛选任务 |
| `/api/backtest/run` | POST | 执行 Python 策略回测 |
| `/api/stocks` | GET | 股票列表与搜索 |
| `/api/sectors` | GET | 板块列表 |

示例：

```bash
curl http://localhost:9081/health
curl "http://localhost:9081/api/kline/600519?days=250"
curl "http://localhost:9081/api/chan/analyze?stock_code=600519&days=250"
curl -X POST http://localhost:9081/api/screening/tasks/1/run
```

## 数据链路

```text
MySQL stock_k_line
        |
        v
KLineProvider -> configured network sources -> normalized K lines
        |                                         |
        v                                         v
   ChanEngine                              Screening/Backtest
        |                                         |
        +---------------- JSON APIs --------------+
```

Fuyao API Key 不是服务启动的必需项，但依赖同花顺行情的股票在数据库 K 线不足时会返回数据源错误。
