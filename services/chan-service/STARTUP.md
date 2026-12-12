# 缠论服务启动指南

## 前提条件

**必须先启动 Python 缠论服务，再启动 Go 后端（如需 HTTP 模式调用）。**

## 启动缠论服务（端口 9081）

### 方式1：使用启动脚本（推荐）

```bash
cd /Users/shangning/project/lake
bash services/chan-service/start.sh
```

启动脚本会自动：
- 查找 `config.yaml` 并读取配置（数据库、Fuyao API 等）
- 校验 Python 环境和依赖
- 启动 FastAPI 服务

### 方式2：手动启动

```bash
cd /Users/shangning/project/lake
# 确保配置了 Fuyao API Key 环境变量
export FUYAO_API_KEY="your-api-key"
export DB_HOST=127.0.0.1
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=change-me
export DB_NAME=stock_system

# 启动服务
python3 services/chan-service/main.py
```

### 方式3：后台运行

```bash
nohup python3 services/chan-service/main.py > /tmp/chan-service.log 2>&1 &
```

## 启动后验证

```bash
# 健康检查
curl http://localhost:9081/health

# 缠论分析（需要有效的 Fuyao API Key）
curl "http://localhost:9081/api/chan/analyze?stock_code=603986&days=250&adjust=forward"

# 股票列表
curl "http://localhost:9081/api/stocks?page=1&size=20"

# 板块列表
curl http://localhost:9081/api/sectors
```

## 配置说明

缠论服务自动从 `config.yaml` 读取以下配置：

| 配置项 | config.yaml 路径 | 环境变量覆盖 | 说明 |
|--------|-----------------|-------------|------|
| 数据库地址 | `database.host` | `DB_HOST` | 默认 127.0.0.1 |
| 数据库端口 | `database.port` | `DB_PORT` | 默认 3306 |
| 数据库用户 | `database.user` | `DB_USER` | 默认 root |
| 数据库密码 | `database.password` | `DB_PASSWORD` | 默认 change-me |
| 数据库名称 | `database.dbname` | `DB_NAME` | 默认 stock_system |
| Fuyao API Key | `fuyao.api_key` | `FUYAO_API_KEY` | 用于网络回退 |
| Fuyao API URL | `fuyao.api_url` | `FUYAO_API_URL` | 默认 https://fuyao.aicubes.cn |
| 服务端口 | - | `CHAN_SERVICE_PORT` | 默认 9081 |

## 数据链路

```
缠论分析请求 (stock_code=603986)
    │
    ▼
① K线数据获取（kline_provider.py）
    ├── 优先从 MySQL stock_k_line 表查询
    ├── 不足 80% → 调用同花顺 Fuyao API 获取
    └── 两段都无数据 → 返回 404
    │
    ▼ ② 缠论计算（chan_engine.py）
    注意：CChan 构造函数使用 data_src="custom:FuyaoAPI.FuyaoDataSrc"
    让 chanpy 库从 Fuyao API 网络获取数据，传入的 klines 参数被忽略。
    因此：Fuyao API Key 必须有效，否则分析会失败。
    分形 → 笔 → 线段 → 中枢 → 买卖点
    │
    ▼ ③ 返回 JSON
    { stock_code, klines, bi_list, zhongshu_list, bsp_list }
```

## 新增接口

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/chan/analyze?stock_code=&days=&adjust=` | GET | 缠论分析（K线→笔→中枢→买卖点） |
| `/api/stocks?keyword=&sector_id=&page=&size=` | GET | 股票列表（分页+搜索） |
| `/api/stocks/<stock_code>` | GET | 单只股票详情 |
| `/api/sectors` | GET | 板块列表 |
| `/api/sectors/<id>/stocks?keyword=&page=&size=` | GET | 板块股票列表 |

## 数据源状态

| 数据源 | 状态 | 说明 |
|--------|------|------|
| MySQL stock | ✅ 可用 | 11680 只股票、41 个板块 |
| MySQL stock_k_line | ✅ 可用 | 约 27962 条 K 线（部分股票） |
| 同花顺 Fuyao API | ⚠️ Key 无效 | 当前 API Key 已过期（code 2003），缠论分析无法执行 |
| 新浪财经 | ✅ 可用 | 可通过 `./lake-kline` 工具采集入库 |

## 注意事项

1. **缠论分析依赖 Fuyao API Key 有效**。当前 Key 无效（`2003: Invalid or revoked API key`），如需使用缠论分析功能，需要：
   - 在 `config.yaml` 的 `fuyao.api_key` 中更新有效 Key
   - 重启缠论服务

2. **MySQL 中缺少 K 线的股票**，缠论分析会失败。可通过 `./lake-kline` 工具采集 K 线数据入库。

3. **CChan 构造函数不使用传入的 klines 参数**——它与 Legacy 模式（`chan_wrapper.py`）一致，通过 `data_src="custom:FuyaoAPI.FuyaoDataSrc"` 让 chanpy 库从网络获取数据。这是一个设计选择，而非 bug。
