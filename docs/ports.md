# 端口规范

## 规则

- 容器内部端口固定，不随宿主机环境变化。
- 宿主机端口通过 `LAKE_*_PORT` 配置。
- 服务间调用使用 Docker 服务名和内部固定端口。
- 生产环境只默认暴露 Web 端口。
- 开发覆盖配置才暴露 API、Python 和 MySQL。

## 内部端口

| 服务 | 内部端口 | 说明 |
|---|---:|---|
| `web` | 80 | Nginx 静态文件和 `/api` 反向代理 |
| `api` | 9080 | Go HTTP API |
| `chan` | 9081 | Python 缠论服务 |
| `mysql` | 3306 | MySQL |
| `init` | - | 一次性任务，无监听端口 |

## 宿主机端口

| 变量 | 默认值 | 服务 | 何时暴露 |
|---|---:|---|---|
| `LAKE_WEB_PORT` | 8080 | Web/Nginx | 生产默认 |
| `LAKE_API_PORT` | 9080 | Go API | `docker-compose.dev.yml` |
| `LAKE_CHAN_PORT` | 9081 | Python 缠论 | `docker-compose.dev.yml` |
| `LAKE_MYSQL_PORT` | 3306 | MySQL | `docker-compose.dev.yml` |
| `LAKE_WEB_DEV_PORT` | 3000 | Vite 开发服务器 | 本地 `npm run dev` |

## 内部调用

```text
api -> mysql:3306
api -> chan:9081
chan -> mysql:3306
web -> api:9080
```

不应使用 `localhost` 访问另一个容器。

## 可选 Traefik

如果后续增加 Traefik，占用标准公网端口：

| 端口 | 用途 |
|---:|---|
| 80 | HTTP 和跳转 HTTPS |
| 443 | HTTPS |

启用 Traefik 后应取消 `web` 的宿主机端口映射，仅由 Traefik 对外提供服务。
