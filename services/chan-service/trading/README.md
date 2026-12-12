# Chan Service Trading Engine

本目录是 `chan-service` 内部使用的 Python 策略与行情适配代码，不再作为独立工具发布。

主要模块：

- `screening.py`：读取数据库任务和策略配置，执行形态筛选并写入结果。
- `backtest_service.py`：通过统一行情服务执行策略历史回测。
- `strategies/`：长下影线、MACD 背离、金针探底和放量策略。
- `akshare_kline.py`：AKShare 日线适配器。
- `utils.py`：日志、代码校验和通用缓存工具。
- `chanpy_lib/`：来自 `Vespa314/chan.py` 的缠论计算依赖，保留上游 MIT License。

对外接口由上一级 `api.py` 提供：

```text
GET  /api/kline/{stock_code}
GET  /api/kline/akshare/{stock_code}
GET  /api/chan/analyze
GET  /api/screening/strategies
POST /api/screening/tasks/{task_id}/run
POST /api/backtest/run
```

策略默认值、同花顺参考公式和启用状态由 `scripts/migrations/001_baseline.sql` 初始化，运行配置统一来自 `chan-service` 的环境变量或根目录 `config.yaml`。
