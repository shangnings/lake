# Contributing

感谢参与 Lake。

## 开发流程

1. Fork 仓库并创建功能分支。
2. 修改代码并补充测试。
3. 本地执行：

```bash
GOCACHE=/tmp/lake-go-cache go test ./...
cd web && npm ci && npm run build
python3 -m py_compile services/chan-service/*.py
docker compose config --quiet
```

4. 提交 Pull Request，说明变更、验证方式和配置变化。

## 约定

- Go 新代码不要使用 `any`。
- 不提交真实 API Key、Token、数据库密码或生产配置。
- 数据库结构变更需要包含迁移和兼容说明。
- 前端、后端或配置变更需要同步文档。
