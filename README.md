# wasteland

个人起始页与信息聚合工作台，包含 Go（Gin + GORM + Redis）DDD 后端与 React + TypeScript + Redux Toolkit FSD 前端。

## 目录结构

- `backend/`：Go 后端服务，遵循 [DDD 后端编程指南](.agents/rules/ddd.md)
- `frontend/`：React 前端应用，遵循 [FSD 前端架构指南](.agents/rules/fsd.md) 与 [响应式与字号规范](.agents/rules/responsive.md)
- `docs/`：产品建模、UX 规范、数据模型、API 规范与部署指南

## 本地开发

### 1. 准备依赖环境

- Go 1.26+、Node.js 20+
- 本地运行 MySQL 8.0+（创建 `wasteland` 库，字符集 `utf8mb4`）与 Redis

按顺序执行数据库迁移脚本：

```bash
mysql -u root -p wasteland < backend/migrations/000001_create_users_tables.sql
mysql -u root -p wasteland < backend/migrations/000002_create_user_credentials_table.sql
mysql -u root -p wasteland < backend/migrations/000003_create_user_preferences_table.sql
mysql -u root -p wasteland < backend/migrations/000004_add_user_credentials_provider_index.sql
```

### 2. 配置本地私有覆盖

默认非敏感开发配置位于 [backend/config.dev.yaml](backend/config.dev.yaml)（受 Git 追踪，严禁填入真实密钥）。如需填写本机数据库密码、飞书 OAuth 凭据或加密密钥，请新建已被 `.gitignore` 忽略的 `backend/config.local.yaml` 仅覆盖差异字段。

### 3. 启动服务

```bash
# 启动后端（默认监听 :8080）
make be

# 启动前端（默认监听 :5173，已配置 /api 代理至 127.0.0.1:8080）
make fe
```

## 常用检查

```bash
# 后端静态检查与竞态测试
cd backend && go vet ./... && go test -race ./...

# 前端类型检查与生产构建
cd frontend && npm run build
```

## 核心文档入口

- [数据模型规范](docs/07_data_model/user_domain_model.md) / [认证实体模型](docs/07_data_model/auth_entities.md)
- [认证 API](docs/08_api_specification/auth_feishu_api.md) / [用户 API](docs/08_api_specification/user_api.md) / [热点 API](docs/08_api_specification/hot_topic_api.md) / [阅读 API](docs/08_api_specification/reading_api.md)
- [多端响应式与字号规范](docs/05_ux_specification/responsive_and_typography.md)
- [后端自动化部署指南](docs/11_integration_and_deployment/backend_ci_cd_guide.md) / [前端自动化部署指南](docs/11_integration_and_deployment/frontend_ci_cd_guide.md)
