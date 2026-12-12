# 版本管理规范

Lake 使用版本开发分支、Semantic Versioning、Pull Request 和 Tag 驱动发布。

## 分支

- `main` 是受保护的稳定分支，只能通过 Pull Request 合并。
- `develop/0.1.0` 是当前版本开发分支，集成进入 `0.1.0` 的功能、修复和文档。
- 功能、修复和重构使用短生命周期分支：`feat/`、`fix/`、`refactor/`、`docs/`、`chore/`，默认合并到当前 `develop/*`。
- 版本开发完成后，从 `develop/0.1.0` 创建到 `main` 的 Pull Request。
- 必须等待 CI 和 Security 全部通过，再由维护者人工合并，不自动合并。
- `0.1.0` 开发期间不创建版本标签。

提交信息保留项目前缀，并推荐 Conventional Commit 类型：

```text
[lake] feat(chan): add screening API
[lake] fix(kline): handle missing database rows
[lake] docs(readme): update deployment guide
```

## 版本号

使用 `vMAJOR.MINOR.PATCH`：

- `MAJOR`：破坏 API、配置、数据库或部署兼容性。
- `MINOR`：向后兼容的新功能。
- `PATCH`：向后兼容的修复、文档和构建调整。
- 预发布版本使用 `vX.Y.Z-rc.N`。

Git 标签是版本号的唯一真源，不再额外维护重复的版本文件。

## 发布流程

```bash
git switch develop/0.1.0
git pull --ff-only

# 确认 CHANGELOG、迁移和文档完成
git push origin develop/0.1.0
gh pr create --base main --head develop/0.1.0

# CI 和 Security 通过后由维护者人工合并
```

只有维护者完成合并并决定正式发布后，才从 `main` 创建标签：

```bash
git switch main
git pull --ff-only
git tag -a vX.Y.Z -m "Lake vX.Y.Z"
git push origin vX.Y.Z
```

标签触发 `.github/workflows/release.yml`：

1. 构建并推送 `lake-api`、`lake-chan`、`lake-web`。
2. 生成版本、主次版本、`sha-<short>` 和稳定版 `latest` 标签。
3. 自动创建 GitHub Release。

生产环境必须固定完整版本标签，不要使用 `latest`。

## 数据库迁移

- 迁移位于 `scripts/migrations/`，文件名使用三号段编号。
- 已发布迁移不可修改；变更必须新增下一版本。
- `schema_migrations` 记录版本、名称、SHA-256 校验和与执行时间。
- 数据库变更遵循 expand/migrate/contract，确保至少一个版本可以安全回滚。

## 回滚

应用回滚使用上一稳定镜像版本：

```text
lake-api:vX.Y.Z
lake-chan:vX.Y.Z
lake-web:vX.Y.Z
```

三个镜像必须使用同一个产品版本。数据库回滚优先采用前向修复，不建议直接回退 DDL。
