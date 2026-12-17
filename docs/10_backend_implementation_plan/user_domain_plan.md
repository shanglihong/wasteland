# User 领域后端实现计划

本计划对应数据模型规范 [user_domain_model.md](../07_data_model/user_domain_model.md)、用户接口规范 [user_api.md](../08_api_specification/user_api.md) 与认证协议规范 [auth_feishu_api.md](../08_api_specification/auth_feishu_api.md)，遵循 [DDD 后端编程指南](../../.agents/rules/ddd.md)，覆盖 `user` 领域的查询与创建能力、`GET /api/users/me` 迁移及飞书登录回调接入改造。

---

## 一、 模块与文件清单

| 层级 | 文件路径 | 职责说明 |
| :--- | :--- | :--- |
| 迁移脚本 | `backend/migrations/000001_create_users_tables.sql`、`000002_create_user_credentials_table.sql`、`000003_create_user_preferences_table.sql`、`000004_add_user_credentials_provider_index.sql` | 显式管理 `users`、`user_identities`、`user_credentials`（含 `idx_provider_id`）与 `user_preferences` 建表及索引 DDL |
| 公共契约 | `backend/src/common/apperr/error.go` | 维护 `USER_INVALID_PARAMS`、`USER_NOT_FOUND`、`USER_CREDENTIAL_UNCONFIGURED`、`USER_WEREAD_KEY_INVALID`、`USER_WEREAD_UNAVAILABLE`、`AUTH_USER_DISABLED` 等错误码及 `Kind` 映射 |
| 配置层 | `backend/src/common/config/config.go`、`loader.go` | 在 `UserConfig` 下维护 `SecretKey`；在顶层 `WeReadConfig`（`weread.*` / `WEREAD_*`）下维护微信读书网关探测配置（`gateway_url`、`skill_version`、`http_timeout`） |
| 协议错误映射 | `backend/src/api/errors.go` | 集中映射 `KindUserWeReadKeyRejected`（`400 USER_WEREAD_KEY_INVALID`）、`KindUserWeReadUnavailable`（`502 USER_WEREAD_UNAVAILABLE`）及偏好配置等错误 |
| 领域层 | `backend/src/domain/user/entity.go`、`credential_entity.go`、`preference_entity.go` | `Status`、`User` 聚合根、`Identity` 与 `Credential` 子实体、`Preferences`/`QuickLink`/`SearchEngine` 值对象、密钥格式校验与脱敏摘要 |
| 领域层 | `backend/src/domain/user/errors.go` | `ErrUserNotFound`、`ErrUserAlreadyExists`、`ErrIdentityAlreadyBound`、`ErrInvalidUser`、`ErrInvalidIdentity`、`ErrInvalidCredential`、`ErrInvalidCredentialSecret`、`ErrCredentialCipherUnconfigured`、`ErrCredentialVerifyRejected`、`ErrCredentialVerifyUnavailable`、`ErrInvalidQuickLinks`、`ErrInvalidSearchEngines` |
| 领域层 | `backend/src/domain/user/port.go` | 收拢 `Repository`、`CredentialVerifier` 与 `DomainService` 接口 |
| 领域层 | `backend/src/domain/user/service.go`、`credential_service.go`、`preference_service.go` | `DomainService` 实现（查询、建档、外部凭据绑定/解绑/批量枚举、个人偏好保存/重置） |
| 基础设施层 | `backend/src/infrastructure/weread/credential_verifier.go` | 实现 `domain/user.CredentialVerifier`，请求微信读书 Agent Gateway `/user/notebooks`（`count: 1`）完成实时连通性探测，禁止 3xx 重定向并区分鉴权失败与上游不可用 |
| 基础设施层 | `backend/src/infrastructure/mysql/user_model.go`、`user_credential_model.go`、`user_preference_model.go` | 私有落库模型 `userDO`、`userIdentityDO`、`userCredentialDO`、`userPreferenceDO` 及 DO <-> Domain 映射函数 |
| 基础设施层 | `backend/src/infrastructure/mysql/user_repository.go`、`user_credential_repository.go`、`user_preference_repository.go` | `Repository` 的 GORM/MySQL 实现，内部消化聚合写入事务并处理 `ErrRecordNotFound` 与 MySQL `1062` 唯一键冲突映射 |
| 应用层 | `backend/src/application/user/service.go` | `user` 用例应用服务契约与实现（编排 `GetCurrentUser`、`BindWeReadKey`、`UnbindWeReadKey`、`UpdateQuickLinks`、`ResetQuickLinks`、`UpdateSearchEngines`、`ResetSearchEngines`；换绑/解绑后最佳努力清理阅读进度快照） |
| 驱动层 | `backend/src/api/user/handler.go` | 用户 HTTP 驱动层入口，注册 `GET /api/users/me`、`PUT / DELETE /api/users/me/weread`、`PUT / DELETE /api/users/me/preferences/quick-links`、`PUT / DELETE /api/users/me/preferences/search-engines`（默认受全局 Session 中间件保护） |
| 应用层（改造） | `backend/src/application/auth/service.go` | `LoginWithFeishu` 直接编排 `domain/user.DomainService` 与 `domain/auth.DomainService`；移除原 `GetCurrentUser` |
| 驱动层（改造） | `backend/src/api/auth/handler.go` | 移除原 `GET /api/auth/me`，回调错误码白名单补充 `AUTH_USER_DISABLED` |
| 依赖容器（改造） | `backend/src/container/container.go` | 装配 `userRepo`、`wereadVerifier`、`userDomainService`、`userService`、`userHandler`，并向 `authService` 注入 `userDomainService` |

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

### 2.3 微信读书密钥绑定与实时连通性校验
1. `application/user.BindWeReadKey` 首先校验当前会话用户存在且处于 `active` 状态（`requireActiveUser`）。
2. 调用 `domainuser.ValidateCredentialSecret(CredentialProviderWeRead, req.APIKey)` 进行本地格式校验与首尾空白规范化；不合法时直接返回 `400 USER_INVALID_PARAMS`，不向上游网关发起请求。
3. 通过 `weread` 渠道对应的 `domainuser.CredentialVerifier.Verify(ctx, normalizedKey)` 向微信读书官方 Agent Gateway（`POST https://i.weread.qq.com/api/agent/gateway`）发送 `{"api_name":"/user/notebooks","count":1,"skill_version":"<配置版本>"}` 探测请求（Header 携带 `Authorization: Bearer <key>`，禁止 3xx 自动重定向、限制响应体 `1 MiB`、默认超时 `5s`）：
   - HTTP `200` 且返回合法 JSON 对象、无非零或非法类型 `errcode`/`errCode`，且显式带 `errcode: 0` 或包含 `/user/notebooks` 正常响应核心字段（`books`/`totalBookCount`/`totalNoteCount`） -> 判定连通有效；
   - HTTP `401`/`403` 或 JSON 返回鉴权类错误码 `-2010`/`-2012`/`-2013` -> 返回 `domainuser.ErrCredentialVerifyRejected`，由应用层/协议层映射为 `400 USER_WEREAD_KEY_INVALID` 拒绝落库；
   - 网络超时、重定向拦截、HTTP `429`/`5xx`、非 JSON 响应、非整型 `errcode`、陌生结构 JSON 对象或其他非零 `errcode` -> 返回 `domainuser.ErrCredentialVerifyUnavailable`，映射为 `502 USER_WEREAD_UNAVAILABLE`；
   - 若未注册对应渠道校验器，按安全失败原则直接返回 `502 USER_WEREAD_UNAVAILABLE`，严禁静默跳过校验。
4. 连通性探测通过后，调用 `domainuser.DomainService.BindCredential` 完成 AES-256-GCM 加密并幂等写入 `user_credentials`，仅返回脱敏摘要 `WeReadBindingView`。

---

## 三、 验证与测试矩阵

- **`domain/user` 单元测试**：覆盖实体字段裁剪与长度边界校验、状态判断、雪花 ID 生成失败、查询空参拦截、正常创建与仓储错误透传。
- **`infrastructure/mysql` 单元测试**：覆盖 `userDO`/`userIdentityDO` 双向映射、空可选字段写入、`Create` 内部事务提交与冲突自动回滚（含不污染内存 ID 校验）、MySQL `1062` 与 `gorm.ErrDuplicatedKey` 唯一键识别及空客户端防护。
- **`infrastructure/weread` 凭据校验单元测试**：使用内存 `RoundTripper` / `httptest.ResponseRecorder` 覆盖校验成功（`200` 无 `errcode` / `errcode: 0`）、鉴权拒绝（HTTP `401`/`403`、`errcode` `-2010`/`-2012`/`-2013`、`errCode` 兼容）、上游不可用（超时、3xx 重定向拦截、`500`/`429`、非 JSON、未知非零 `errcode`、超大响应体）及错误消息不泄露明文密钥断言。
- **`application/user` & `api/user` 单元测试**：覆盖 `GetCurrentUser`、`BindWeReadKey`（格式非法不调上游、上游拒绝返回 `400 USER_WEREAD_KEY_INVALID` 且不写库、上游不可用返回 `502 USER_WEREAD_UNAVAILABLE` 且不写库、校验器缺失返回 `502`、校验通过后正常加密入库）及路由契约。
- **`application/auth` & `api/auth` 单元测试**：覆盖首次飞书登录自动建档、老用户再次登录复用既有 `user_id`、并发创建冲突自动回查幂等、禁用账号拒绝登录并 302 跳转 `/?auth_error=AUTH_USER_DISABLED`。
- **全量检查**：在 `backend/` 目录执行 `go test ./...` 与 `go vet ./...` 全部通过。
