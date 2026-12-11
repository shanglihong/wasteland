# User 领域后端实现计划

本计划对应数据模型规范 [user_domain_model.md](../07_data_model/user_domain_model.md)、用户接口规范 [user_api.md](../08_api_specification/user_api.md) 与认证协议规范 [auth_feishu_api.md](../08_api_specification/auth_feishu_api.md)，遵循 [DDD 后端编程指南](../../.agents/rules/ddd.md)，覆盖 `user` 领域的查询与创建能力、`GET /api/users/me` 迁移及飞书登录回调接入改造。

---

## 一、 模块与文件清单

| 层级 | 文件路径 | 职责说明 |
| :--- | :--- | :--- |
| 迁移脚本 | `backend/migrations/000001_create_users_tables.sql` | 显式管理 `users` 与 `user_identities` 建表 DDL |
| 公共契约 | `backend/src/common/apperr/error.go` | 新增 `USER_INVALID_PARAMS`、`USER_NOT_FOUND`、`USER_IDENTITY_CONFLICT`、`AUTH_USER_DISABLED` 错误码及 `Forbidden`、`NotFound`、`Conflict` 构造函数 |
| 领域层 | `backend/src/domain/user/entity.go` | `Status`、`User` 聚合根、`Identity` 子实体、构造函数与不变式校验 |
| 领域层 | `backend/src/domain/user/errors.go` | `ErrUserNotFound`、`ErrUserAlreadyExists`、`ErrIdentityAlreadyBound`、`ErrInvalidUser`、`ErrInvalidIdentity` |
| 领域层 | `backend/src/domain/user/port.go` | 收拢 `IDGenerator`、`Repository` 与 `DomainService` 接口 |
| 领域层 | `backend/src/domain/user/service.go` | `DomainService` 实现（`GetByUserID`、`GetByIdentity`、`CreateUser`） |
| 基础设施层 | `backend/src/infrastructure/mysql/user_model.go` | 私有落库模型 `userDO`、`userIdentityDO` 及 DO <-> Domain 映射函数 |
| 基础设施层 | `backend/src/infrastructure/mysql/user_repository.go` | `Repository` 的 GORM/MySQL 实现，内部消化聚合写入事务并处理 `ErrRecordNotFound` 与 MySQL `1062` 唯一键冲突映射 |
| 应用层 | `backend/src/application/user/service.go` | `user` 用例应用服务契约与实现（聚焦对外承载的 `GetCurrentUser` 用例） |
| 驱动层 | `backend/src/api/user/handler.go` | 用户 HTTP 驱动层入口，注册 `GET /api/users/me`（默认受全局 Session 中间件保护） |
| 应用层（改造） | `backend/src/application/auth/service.go` | `LoginWithFeishu` 直接编排 `domain/user.DomainService` 与 `domain/auth.DomainService`；移除原 `GetCurrentUser` |
| 驱动层（改造） | `backend/src/api/auth/handler.go` | 移除原 `GET /api/auth/me`，回调错误码白名单补充 `AUTH_USER_DISABLED` |
| 依赖容器（改造） | `backend/src/container/container.go` | 装配 `userRepo`、`userDomainService`、`userService`、`userHandler`，并向 `authService` 注入 `userDomainService` |

---

## 二、 核心流程与边界约定

### 2.1 创建用户与聚合持久化事务
1. `domainuser.DomainService.CreateUser` 生成雪花 `user.UserID`、赋予 `StatusActive("active")`、校验聚合及可选初始 `Identity` 不变式，调用 `Repository.Create` 落库。
2. `infrastructure/mysql.UserRepository.Create` 在基础设施层内部开启数据库事务，依次写入 `users` 与 `user_identities`；若任一步失败（含 MySQL `1062` 唯一键冲突），事务自动回滚并将冲突错误精确转换为 `domainuser.ErrUserAlreadyExists` / `domainuser.ErrIdentityAlreadyBound`；仅在事务提交成功后统一回填自增 `ID`。

### 2.2 飞书登录接入与并发幂等
1. 换票拉取 `OAuthIdentity` 后，`application/auth` 直接调用 `domain/user.DomainService.GetByIdentity(ctx, feishu, identity.OpenID)`。
2. 若命中已有用户：
   - `!user.IsActive()` -> 返回 `403 AUTH_USER_DISABLED`，拒绝签发会话；
   - `user.IsActive()` -> 直接复用该用户的 `UserID` 与主档展示资料签发 Redis 会话。
3. 若返回 `domainuser.ErrUserNotFound`：
   - 调用 `domain/user.DomainService.CreateUser` 创建新用户并绑定飞书身份（若 `identity.DisplayName` 为空，使用默认渠道名称「飞书用户」）；
   - 若因同用户并发回调触发 `domainuser.ErrIdentityAlreadyBound`，立即执行一次 `GetByIdentity` 回查并校验账号状态，保证登录严格幂等。
4. 当前登录用户查询已迁移至 `GET /api/users/me`（`api/user` -> `application/user.GetCurrentUser` -> `domain/user.GetByUserID`），查库校验用户存在且处于 `active` 状态后返回主档资料，未命中或已禁用统一返回 `401 AUTH_UNAUTHORIZED`。

---

## 三、 验证与测试矩阵

- **`domain/user` 单元测试**：覆盖实体字段裁剪与长度边界校验、状态判断、雪花 ID 生成失败、查询空参拦截、正常创建与仓储错误透传。
- **`infrastructure/mysql` 单元测试**：覆盖 `userDO`/`userIdentityDO` 双向映射、空可选字段写入、`Create` 内部事务提交与冲突自动回滚（含不污染内存 ID 校验）、MySQL `1062` 与 `gorm.ErrDuplicatedKey` 唯一键识别及空客户端防护。
- **`application/user` & `api/user` 单元测试**：覆盖 `GetCurrentUser`（正常返回主档、无会话 401、用户不存在 401、账号禁用 401、数据库异常 500）及 `GET /api/users/me` 路由契约。
- **`application/auth` & `api/auth` 单元测试**：覆盖首次飞书登录自动建档、老用户再次登录复用既有 `user_id`、并发创建冲突自动回查幂等、禁用账号拒绝登录并 302 跳转 `/?auth_error=AUTH_USER_DISABLED`。
- **全量检查**：在 `backend/` 目录执行 `go test ./...` 与 `go vet ./...` 全部通过。
