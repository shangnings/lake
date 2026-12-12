# Docker Compose 部署

## 快速开始

```bash
cp .env.example .env
# 编辑 .env，至少设置 MYSQL_PASSWORD、MYSQL_ROOT_PASSWORD 和 FUYAO_API_KEY
docker compose up -d --build
```

访问：

```text
http://localhost:8080
```

查看状态：

```bash
docker compose ps
docker compose logs -f api
docker compose logs -f chan
```

## 服务

- `web`: React 静态文件和 Nginx，对外暴露 `LAKE_WEB_PORT`
- `api`: Go 业务 API，仅内部网络访问
- `chan`: Python 行情、缠论、形态筛选和回测服务，仅内部网络访问
- `mysql`: MySQL 8，数据保存在 `mysql_data` 卷
- `init`: 一次性数据库初始化服务

## 配置

配置优先级：

```text
环境变量 > LAKE_CONFIG_FILE 指定文件 > 默认值
```

Go 使用 `LAKE_*`，同时兼容以下旧变量：

- `DB_HOST`、`DB_PORT`、`DB_USER`、`DB_PASSWORD`、`DB_NAME`
- `FUYAO_API_KEY`、`FUYAO_API_URL`
- `CHAN_SERVICE_URL`

Python 使用 `DB_*`、`FUYAO_*` 和 `CHAN_SERVICE_*`。

完整端口约定见 [ports.md](ports.md)。

## 开发模式

开发覆盖配置会公开 MySQL、Go API 和 Python 端口：

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build
```

## 数据库初始化

`init` 服务执行：

1. `scripts/migrations/001_baseline.sql`
2. `data/seed_sectors.sql`
3. `data/seed_stocks.sql`
4. `data/seed_indices.sql`

每个版本成功后写入 `schema_migrations`，并记录 SHA-256 校验和。设置 `SEED_DATA=false` 可以只建表、不导入种子数据。

## 升级

```bash
docker compose pull
docker compose build
docker compose up -d
```

MySQL 数据卷不会因普通重启或重建容器而删除。只有明确需要清空数据时才执行：

```bash
docker compose down -v
```

该命令会删除数据库数据，请先备份。
