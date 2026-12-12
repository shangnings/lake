# Changelog

本项目遵循 [Semantic Versioning](https://semver.org/) 和 [Keep a Changelog](https://keepachangelog.com/)。

## Unreleased

## [0.1.0] - Unreleased

### Added

- 拆分 Go API、Python Chan Service 和 React Web 三个可独立构建的服务镜像。
- 增加 Docker Compose、开发覆盖配置、健康检查和 `/ready` 就绪检查。
- 增加 `lake-init` 数据库初始化和顺序迁移机制。
- 数据库迁移记录增加 SHA-256 校验和，并兼容旧版 `001_bootstrap`。
- 增加板块、股票名称、市场信息和常用指数初始化数据。
- 增加同花顺公式策略定义、策略筛选、Python 回测和财经日历能力。
- 增加浅色/深色主题、自选股缠论行情、市场筛选和名称/代码搜索。
- 增加 GHCR 多镜像发布、GitHub Release、Dependabot 和 Secret Scan。
- Dependabot 改为面向 `develop/0.1.0` 的分组更新，并暂缓工具链和前端框架大版本升级。

### Changed

- Python 交易代码统一迁入 `services/chan-service/trading`。
- Go API 通过 chan-service HTTP API 获取日线、执行缠论分析、策略筛选和回测。
- 端口和运行配置统一使用 `LAKE_*` 环境变量。
- 更新 GitHub Actions、GORM、FastAPI、Uvicorn 和 typing-extensions 的小版本。

### Removed

- 移除 Go API 直接启动 Python 脚本的 Legacy 执行方式。
- 移除重复的 `tools/trading` 独立工具目录。

[Unreleased]: https://github.com/shangnings/lake/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/shangnings/lake/compare/e8a6a1f...develop/0.1.0
