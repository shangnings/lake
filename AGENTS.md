# AGENTS.md — Lake 项目规范

> 单一真源：本文件覆盖全部 3 个 cmd 和 web 子目录。任何工具（AI Agent、CI、CLI）必须以本文件为准。

## 1. 项目定位

**Lake** 是 A 股形态选股系统（简单形态选股系统）：Go 后端 + React 前端，基于同花顺/东方财富等数据源，通过形态策略（趋势、突破、反转、MACD 背离、长下影线、金针探底等）自动筛选股票。

架构边界：
- `cmd/server` — 主 HTTP 服务 (Gin, 端口 9080)
- `cmd/backtest` — 命令行回测工具
- `cmd/kline` — K 线数据采集工具
- `internal/` — 全部业务逻辑 (entity / service / controller / infrastructure / domain)
- `web/` — React 前端 (Vite, 端口 3000)
- `deploy/` — Docker Compose (app + mysql)
- `scripts/` — 数据库初始化脚本 + 部署脚本
- 根目录 — 配置 (config.yaml)

## 2. 构建 / 测试命令

> 全部命令在仓库实测通过，来源标注于右侧。

| 命令 | 说明 | 来源 |
|------|------|------|
| `go build -o lake-server ./cmd/server` | 构建主 HTTP 服务 | `cmd/server/main.go` |
| `go build -o lake-backtest ./cmd/backtest` | 构建回测工具 | `cmd/backtest/main.go` |
| `go build -o lake-kline ./cmd/kline` | 构建 K 线采集工具 | `cmd/kline/main.go` |
| `go build -o lake-init ./cmd/lake-init` | 构建数据库初始化工具 | `cmd/lake-init/main.go` |
| `cd web && npm run build` | 构建前端 (tsc + vite) | `web/package.json` |
| `cd web && npm run dev` | 前端开发服务器 (port 3000) | `web/package.json` |

### Go 测试
- 当前仓库 **没有 Go 测试文件**（`*_test.go` 未检出）。首次添加测试前，需在对应 `internal/` 包下创建。

## 3. 技术栈

### Go 后端
- **Go**: 1.21+ (go.mod 声明)
- **Gin**: v1.9+ (HTTP 框架)
- **GORM**: v1.25+ (MySQL ORM, `gorm.io/gorm` + `gorm.io/driver/mysql`)
- **ZeroLog**: `github.com/rs/zerolog` (日志)
- **gocron**: 定时调度 (用于定时选股任务)
- 数据库: MySQL 8.0 (通过 `database:port=3306` 配置)

### 前端
- **React** 18.2 + **Ant Design** 5.15
- **Vite** 5.1 (前端构建)
- **React Router** 6.22 (路由)
- **React Query** 5.28 (数据获取)
- **TypeScript** 5.3 (strict 模式)
- **Recharts** 3.8 (图表)
- **Lightweight Charts** 5.3 (K 线)

## 4. 运行与部署

| 组件 | 端口 | 说明 |
|------|------|------|
| Go API 内部端口 | 9080 | 容器内 HTTP API |
| Python 缠论内部端口 | 9081 | 容器内 FastAPI，与 Go API 9080 连续 |
| MySQL 内部端口 | 3306 | `stock_system` 数据库 |
| Web 容器内部端口 | 80 | Nginx 静态文件和 `/api` 代理 |
| Web 宿主机默认端口 | 8080 | `LAKE_WEB_PORT` |
| 前端 dev server | 3000 | `LAKE_WEB_DEV_PORT` |
| 端口规范文档 | - | `docs/ports.md` |

配置: 根目录 `config.yaml`，字段包含 `server.port`、`database.*`、`fuyao.api_key`。

## 5. 禁止事项

1. **不得移除 `cmd/` 下的任一 main 包** (server / backtest / kline)
2. **不得变更 `internal/` 中已导出 (首字母大写) 的接口签名** — 各 cmd 和 controller 已深度依赖
3. **不得移除 `web/` 目录** — 这是唯一的前端入口
4. **不得在 Go 中使用 `any` 类型** — 使用 `interface{}` 或明确类型（项目中部分代码已使用 `any`，新代码需遵守）
5. **不得修改 `config.yaml` 中 `database` 字段下的连接参数** (host/port/user/password/dbname)
6. **不得在 Vite proxy 中移除 `/api` 代理目标** (`http://localhost:9080`)

## 6. 验收标准

| 维度 | 要求 |
|------|------|
| 构建通过 | 全部 3 个 Go cmd 和 `web/` 必须零错误编译 |
| 测试 | 无 Go 测试文件（当前状态），新增代码必须包含测试或说明不测试理由 |
| 文档 | 涉及端口/接口/配置变更，必须更新本 AGENTS.md |
| Docker 兼容 | 新代码必须通过 `deploy/docker-compose.yml` (`go build -o /dev/null ./cmd/server`) |

## 7. 任务交接格式

| 类型 | 存放路径 | 说明 |
|------|----------|------|
| 方案文档 | `.hermes/plans/` | 实现计划、架构方案 |
| 代码 Diff | Git 提交记录 | commit message 以 `[lake]` 前缀 |
| 变更记录 | 本 AGENTS.md 底部 changelog | 重大变更需记录 |

## Changelog

| 日期 | 变更 | 作者 |
|------|------|------|
| 2026-06-xx | 初始版本: 基于仓库 `cmd/` + `web/` 结构生成 | Agent |
| 2026-12-11 | 自选股行情抽离为可复用 `StockQuoteChart`，支持日/周/月/季/年周期、复权、均线、成交量及缩放 | Codex |
| 2026-12-11 | 通用行情组件增加 MACD 子图，缠论分析页复用 `StockQuoteChart` | Codex |
| 2026-12-12 | 行情组件支持 1/5/15/30/60 分钟线、标的名称、悬停周期信息、均线开关并优化配色；新增东方财富分钟线适配与名称接口 | Codex |
| 2026-12-12 | 通用行情组件支持缠论叠加，可绘制笔、中枢、买卖点并按日 K 切换显示 | Codex |
| 2026-12-12 | 自选股日 K 行情自动复用缠论分析结果展示笔、中枢和买卖点 | Codex |
| 2026-12-12 | Python 交易代码整体迁入 `services/chan-service/trading`，Go 改为通过 chan-service HTTP API 获取日线、执行缠论、筛选与回测 | Codex |
| 2026-12-12 | 增加顺序数据库迁移与 SHA-256 校验、SemVer 发布规范、GHCR 版本标签、Secret Scan 和 Dependabot | Codex |
| 2026-12-12 | `0.1.0` 切换到 `develop/0.1.0` 开发线；通过 PR 合入 `main`，CI 通过后人工合并，开发期间不创建版本标签 | Codex |
| 2026-12-12 | 合并低风险依赖更新，Dependabot 改为面向 `develop/0.1.0` 分组更新并暂缓重大运行时升级 | Codex |
| 2026-12-12 | 股票初始化改用同花顺代码表批量同步名称，并自动修复历史空名称占位数据 | Codex |
| 2026-12-12 | 股票初始化 SQL 扩充为完整 A 股代码表，补充名称、完整代码、交易所和上市日期，并接入 Docker 初始化 | Codex |
| 2026-12-12 | 股票列表将市场筛选与名称/代码搜索拆分为独立功能，二者互不组合 | Codex |
| 2026-12-12 | 自选股添加改为全市场搜索弹窗，支持结果内添加、已添加状态和按代码由后端补全股票信息 | Codex |
| 2026-12-12 | 策略管理新增只读同花顺参考公式，默认公式自动回填并同步初始化 SQL，支持查看复制且不参与后端执行 | Codex |
| 2026-12-12 | 前端升级为“Lake 缠论图谱”图表工作台，压缩导航和自选栏、扩大行情画布并统一深色行情配色 | Codex |
| 2026-12-12 | 自选模块调整至数据概览之后，搜索、添加和清空操作重排到左侧自选列表上方 | Codex |
| 2026-12-12 | 全站新增白色/黑色主题切换并持久化，Ant Design、业务卡片、自选工作台和行情画布同步换肤 | Codex |
| 2026-12-12 | 自选页移除行情/第三方页签，固定展示行情图并增加同花顺、东方财富、雪球新窗口跳转 | Codex |
| 2026-12-12 | 财经日历新增数据库缓存、页面即时刷新和每6小时同步任务，并优化筛选统计与展示布局 | Codex |
| 2026-12-12 | 财经日历将美联储议息、CPI、PPI 等重点宏观事件日期标红并增加图例 | Codex |
| 2026-12-12 | 自选行情修正中枢笔序号到 K 线位置的映射，并将中枢上层高亮绘制和编号展示 | Codex |
| 2026-12-12 | 行情默认可视范围调整为最近若干周期 K 线，放大初始蜡烛图显示并保留完整历史查看 | Codex |
| 2026-12-12 | 股票池新增核心宽基指数初始化数据，使用 instrument_type 区分并在策略执行时排除指数 | Codex |
| 2026-12-12 | 上证指数、深证成指、创业板指等指数支持自选搜索、准确代码匹配和专属指数 K 线/缠论行情 | Codex |
| 2026-12-12 | 自选行情首次打开时的默认可视 K 线数量减半，蜡烛图宽度放大一倍 | Codex |
| 2026-12-12 | 开源部署重构为 web/api/chan/mysql/init 多服务 Compose，增加环境变量配置、lake-init、健康检查和 CI/GHCR | Codex |
| 2026-12-12 | 统一服务内部端口和宿主机映射变量，新增端口规范文档并支持 Vite 开发端口配置 | Codex |
| 2026-12-12 | 将 Python 缠论服务端口从 8081 调整为 9081，与 Go API 9080 连续规范化 | Codex |
