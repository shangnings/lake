# Lake 缠论图谱

[![CI](https://github.com/shangnings/lake/actions/workflows/ci.yml/badge.svg)](https://github.com/shangnings/lake/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Lake 是一个面向 A 股研究的缠论可视化工作台。它将缠论笔、中枢、买卖点直接绘制在 K 线图上，同时提供自选股行情、指数行情、形态策略选股、回测、财经日历和任务调度等能力。

项目采用 Go + Python + React 的混合架构，支持通过 Docker Compose 部署，适合本地研究、二次开发和自托管。

## 核心功能

- 缠论 K 线图：在日、周、月、季、年及分钟周期行情上展示笔、中枢和买卖点。
- 自选股工作台：集中管理自选股，直接查看放大后的交互式行情图。
- 指数行情：内置上证指数、深证成指、创业板指等常用指数种子数据。
- 股票检索：按所属市场筛选，并可独立按股票名称或代码搜索。
- 多数据源：支持同花顺系数据服务、东方财富、腾讯、Sina、Snowball、AKShare 等适配器。
- 策略与回测：内置趋势、突破、反转、MACD 背离、长下影线、金针探底、放量等策略，并提供回测入口。
- 任务调度：使用 gocron 执行选股任务，结果持久化到 MySQL。
- 财经日历：展示宏观事件，并突出标记美联储议息、CPI、PPI 等重点日期。
- 主题切换：全站支持浅色和深色主题。
- 外部行情入口：可从自选股直接跳转同花顺、东方财富和雪球。
- 可配置部署：服务端口、数据库、数据源和运行模式均可通过环境变量配置。

## 系统架构

```text
                         +----------------------+
                         |        Browser       |
                         +----------+-----------+
                                    |
                                    v
                         +----------------------+
                         |     Web / Nginx      |
                         |      :80, /api       |
                         +----------+-----------+
                                    |
                                    v
                         +----------------------+
                         |      Go API          |
                         |        :9080         |
                         +------+--------+------+
                                |        |
                     +----------+        +-----------+
                     |                               |
                     v                               v
          +----------------------+        +----------------------+
          |   Python Chan        |        |       MySQL 8        |
          |        :9081         |        |        :3306         |
          | 缠论分析与行情适配   |        | 业务数据和种子数据   |
          +----------------------+        +----------------------+
```

- `web` 提供 React 静态资源，并将 `/api` 反向代理到 Go API。
- `api` 处理业务请求、任务调度、行情聚合和数据库访问。
- `chan` 统一提供 Python 行情适配、缠论计算、形态筛选和策略回测 API。
- `init` 是一次性容器，负责幂等建表和导入板块、股票、指数及策略种子数据。

Go API 不再直接启动 Python 进程。需要 Python 能力的请求统一通过 `http://chan:9081` 调用：

```text
GET  /api/kline/{stock_code}
GET  /api/kline/akshare/{stock_code}
GET  /api/chan/analyze
GET  /api/screening/strategies
POST /api/screening/tasks/{task_id}/run
POST /api/backtest/run
```

## 快速开始

### 环境要求

- Docker 24+
- Docker Compose v2
- 可访问镜像仓库的网络环境
- 实时行情功能需要有效的第三方数据服务凭据

### Docker Compose 部署

```bash
git clone https://github.com/shangnings/lake.git
cd lake

cp .env.example .env
# 编辑 .env，至少设置 MYSQL_PASSWORD、MYSQL_ROOT_PASSWORD 和 FUYAO_API_KEY

docker compose up -d --build
```

首次启动会依次完成 MySQL、数据库初始化、Python 缠论服务和 Go API 的健康检查，最后启动 Web 服务。

访问：

```text
http://localhost:8080
```

查看运行状态：

```bash
docker compose ps
docker compose logs -f init
docker compose logs -f api
docker compose logs -f chan
```

如果暂不配置数据服务凭据，网站仍可启动，但依赖外部行情的功能可能不可用。

## 服务与端口

容器内部端口固定，宿主机端口通过环境变量调整。生产模式默认只公开 Web 端口。

| 服务 | 内部端口 | 默认宿主机端口 | 说明 |
|---|---:|---:|---|
| `web` | 80 | `8080` | Nginx 静态站点和 `/api` 反向代理 |
| `api` | 9080 | 不公开 | Go HTTP API |
| `chan` | 9081 | 不公开 | Python 缠论计算服务 |
| `mysql` | 3306 | 不公开 | MySQL 8.0 |
| `init` | - | - | 一次性数据库初始化任务 |

开发环境需要直接访问后端服务时：

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build
```

| 变量 | 默认值 | 用途 |
|---|---:|---|
| `LAKE_WEB_PORT` | `8080` | 生产 Web 宿主机端口 |
| `LAKE_API_PORT` | `9080` | 开发模式 Go API 端口 |
| `LAKE_CHAN_PORT` | `9081` | 开发模式 Python 服务端口 |
| `LAKE_MYSQL_PORT` | `3306` | 开发模式 MySQL 端口 |
| `LAKE_WEB_DEV_PORT` | `3000` | Vite 本地开发端口 |

完整端口约定见 [docs/ports.md](docs/ports.md)。

## 配置

### 环境变量优先

配置加载顺序为：

```text
环境变量 > LAKE_CONFIG_FILE 指定文件 > 默认值
```

推荐通过 `.env` 配合 Docker Compose 配置。常用变量如下：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `MYSQL_DATABASE` | `stock_system` | 数据库名称 |
| `MYSQL_USER` | `lake` | 应用数据库用户 |
| `MYSQL_PASSWORD` | `change-me` | 应用数据库密码，部署前必须修改 |
| `MYSQL_ROOT_PASSWORD` | `change-root-password` | MySQL root 密码，部署前必须修改 |
| `FUYAO_API_KEY` | 空 | 同花顺系数据服务凭据 |
| `FUYAO_API_URL` | `https://fuyao.aicubes.cn` | 数据服务地址 |
| `SEED_DATA` | `true` | 是否导入股票、板块和指数种子数据 |
| `LAKE_SERVER_MODE` | `release` | Go 服务运行模式 |
| `LAKE_SCHEDULER_ENABLED` | `true` | 是否启用选股调度器 |
| `TZ` | `Asia/Shanghai` | 容器时区 |

Go 服务还支持 `LAKE_DATABASE_*`、`LAKE_FUYAO_*`、`LAKE_CHAN_SERVICE_*` 等细粒度变量；Python 服务使用 `DB_*`、`FUYAO_*` 和 `CHAN_SERVICE_*`。

### 可选 YAML 配置

不使用环境变量时，也可以基于示例配置运行：

```bash
cp configs/config.example.yaml config.yaml
```

`config.yaml` 被视为本地私有配置，已加入 `.gitignore`。请勿将真实密码或 API Key 提交到仓库。

## 本地开发

### 1. 启动 MySQL 并初始化数据

```bash
cp .env.example .env
# 修改 .env 中的数据库密码
docker compose up -d mysql

cp configs/config.example.yaml config.yaml
# 本地运行时将 database.host 改为 127.0.0.1，并填写与 .env 一致的密码

go run ./cmd/lake-init
```

### 2. 启动 Python 缠论服务

```bash
python3 -m venv services/chan-service/.venv
source services/chan-service/.venv/bin/activate
pip install -r services/chan-service/requirements.txt
python3 services/chan-service/main.py
```

默认监听 `http://localhost:9081`。

### 3. 启动 Go API

```bash
go run ./cmd/server
```

默认监听 `http://localhost:9080`。就绪检查：

```bash
curl http://localhost:9080/ready
```

### 4. 启动前端

```bash
cd web
npm ci
npm run dev
```

访问 `http://localhost:3000`。Vite 会将 `/api` 代理到 `http://localhost:9080`，可通过 `LAKE_DEV_API_URL` 覆盖。

## 数据库初始化

`lake-init` 使用顺序迁移和 SHA-256 校验保证初始化可重复执行：

1. 执行 `scripts/migrations/001_baseline.sql` 创建业务表和策略数据。
2. 按版本执行 `data/seed_*.sql` 导入板块、股票和指数。
3. 写入 `schema_migrations`，记录版本、名称、SHA-256 校验和与执行时间。
4. 后续启动自动跳过已完成版本，并拒绝执行内容已变化的旧迁移。

新增数据库变更时必须创建下一个编号文件，例如 `005_add_example.sql`，不能修改已经发布的迁移文件。

只建表、不导入种子数据：

```bash
SEED_DATA=false docker compose up -d --build
```

清空数据库并重新初始化会删除所有持久化数据，仅在明确需要重置时执行：

```bash
docker compose down -v
docker compose up -d --build
```

## 策略、回测与数据工具

项目包含四个 Go 命令：

```bash
go run ./cmd/server      # HTTP API 与调度服务
go run ./cmd/lake-init   # 幂等数据库初始化
go run ./cmd/backtest    # 策略回测
go run ./cmd/kline       # K 线采集工具
```

策略同时支持 Go 实现和 Python 脚本执行。策略定义、同花顺公式表达及参数保存在数据库和初始化 SQL 中，便于在策略管理页面查看和维护。

## 项目结构

```text
lake/
├── build/                    # api、chan、web 的 Dockerfile 与 Nginx 配置
├── cmd/
│   ├── server/               # Go HTTP API
│   ├── backtest/             # 回测命令
│   ├── kline/                # K 线采集命令
│   └── lake-init/            # 数据库初始化命令
├── configs/
│   └── config.example.yaml   # 公开 YAML 配置模板
├── data/                     # 板块、股票、指数种子 SQL
├── docs/                     # 架构、部署、端口和数据设计文档
├── internal/                 # Go 业务、领域、基础设施和路由代码
├── scripts/                  # 初始化 SQL 和运维脚本
├── services/
│   └── chan-service/         # Python 行情、缠论、筛选和回测服务
│       └── trading/          # 策略、数据适配器与 chanpy_lib
├── web/                      # React 18 + Vite + Ant Design 前端
├── docker-compose.yml        # 生产栈
├── docker-compose.dev.yml    # 开发端口覆盖
└── README.md
```

## 开发与校验

提交前建议执行：

```bash
go test ./...
go build ./cmd/server
go build ./cmd/backtest
go build ./cmd/kline
go build ./cmd/lake-init

cd web
npm ci
npm run build
cd ..

python3 -m compileall -q services/chan-service
docker compose config --quiet
```

GitHub Actions 会自动运行 Go 测试和构建、前端构建、Python 语法检查、数据库初始化及三个 Docker 镜像构建。

## 参与贡献

欢迎提交 Issue 和 Pull Request：

- 问题反馈：[GitHub Issues](https://github.com/shangnings/lake/issues)
- 贡献说明：[CONTRIBUTING.md](CONTRIBUTING.md)
- 版本管理：[docs/versioning.md](docs/versioning.md)
- 安全策略：[SECURITY.md](SECURITY.md)
- 行为准则：[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

## 数据与风险声明

Lake 仅用于技术研究、学习和策略验证，不构成任何投资建议。行情数据可能延迟、缺失或受到第三方服务条款限制，使用者应自行核验数据并承担相关风险。

第三方数据服务可能需要单独申请账户和 API 凭据。请遵守数据提供方的授权范围、访问频率限制和再分发要求。

## 开源许可

本项目使用 [MIT License](LICENSE)。

Python 缠论计算依赖包含来自 `Vespa314/chan.py` 的代码，该项目使用 MIT License，其许可证保留在 `services/chan-service/trading/chanpy_lib/LICENSE`。
