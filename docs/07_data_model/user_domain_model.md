# Wasteland User 领域数据模型与领域驱动设计规范

本文档遵循 DDD（领域驱动设计）原则与三层模型隔离规范，定义 Wasteland 后端 `user` 限界上下文的数据模型、持久化表结构与跨层对象映射契约。本规范与 [auth_entities.md](./auth_entities.md) 中的前端认证展示模型保持对齐，并作为后端持久层、领域层与应用层开发的唯一真理之源。

---

## 一、 领域限界上下文 (Bounded Contexts)

### 1.1 上下文定位与职责划分

| 限界上下文 | 领域类型 | 聚合根 | 核心职责 | 本期范围 |
| :--- | :--- | :--- | :--- | :--- |
| **`user`（用户域）** | 支撑域 | `User` | 维护系统内部用户主档、第三方身份绑定关系、外部服务凭据绑定（如微信读书密钥）及个人偏好配置（快捷入口与搜索引擎），保障业务 `user_id` 全局唯一性与凭据加密隔离 | 提供用户查询、创建、微信读书密钥绑定/解绑及个人偏好配置读写能力，并对外提供 `GET /api/users/me`、`PUT/DELETE /api/users/me/weread`、`PUT/DELETE /api/users/me/quick-links`、`PUT/DELETE /api/users/me/search-engines` |
| **`auth`（认证域）** | 支撑域 | `Session` | 负责第三方 OAuth 扫码换票、会话签发、鉴权与注销 | 飞书扫码登录回调编排 `domain/user` 完成身份匹配或建档；不再提供 `/api/auth/me` |

### 1.2 上下文依赖边界

```mermaid
flowchart LR
    APIUser["api/user (/api/users/me*)"] --> AppUser["application/user"]
    APIAuth["api/auth"] --> AppAuth["application/auth"]
    AppAuth -->|跨领域编排| DomainAuth["domain/auth"]
    AppAuth -->|跨领域编排| DomainUser["domain/user"]
    AppUser -->|用例编排| DomainUser
    AppUser -->|实时校验端口| DomainUserPort["domain/user (CredentialVerifier)"]
    InfraMySQL["infrastructure/mysql (UserRepository)"] -.实现 Repository 并内部消化聚合事务.-> DomainUser
    InfraWeRead["infrastructure/weread (CredentialVerifier)"] -.实现 CredentialVerifier 探测官方网关.-> DomainUserPort
    DomainUser -->|共享枚举| CommonAuth["common/auth (Provider)"]
```

> [!IMPORTANT]
> **架构隔离红线**：
> 1. 遵循 DDD 分层约束：应用层仅依赖领域服务接口与公共契约，应用层之间（`application/auth` 与 `application/user`）严禁横向互调；`domain/user` 与 `domain/auth` 彼此完全解耦，仅共享 [provider.go](../../backend/src/common/auth/provider.go) 中的 `Provider` 枚举。
> 2. 第三方底层身份标识（`provider_open_id`、`provider_union_id`、`provider_tenant_key`）与内部物理自增主键 `id` 严禁流出服务端，前端仅消费雪花业务标识 `user_id`（映射为前端 `User.id`）。
> 3. `infrastructure/mysql` 层严禁承载任何业务决策（如雪花 ID 生成、默认账号状态填充、昵称兜底、并发重试），所有业务规则必须收敛在 `domain/user` 与 `application/user` 层。

---

## 二、 全局数据策略 (Global Data Policies)

1. **多用户数据隔离基调**：
   - Wasteland 采用云端多用户形态，由 `users.user_id` 作为全系统跨领域、跨端统一的业务用户标识。所有第三方登录渠道（飞书、微信等）统一通过 `user_identities` 映射至同一套 `user_id` 体系。
2. **主键与业务唯一标识分离策略**：
   - **内部物理主键 `id`**：全表统一使用 `BIGINT UNSIGNED AUTO_INCREMENT` 作为 InnoDB 聚簇主键，避免字符串主键引起页分裂与二级索引膨胀。
   - **业务唯一标识 `user_id`**：`users.user_id` 采用 `VARCHAR(64)`，由 [snowflake.go](../../backend/src/utils/snowflake.go) 在 `domain/user` 层生成 64 位雪花算法十进制字符串，避免前端 JavaScript 53 位安全整数精度丢失，并在 `users` 表建立 `UNIQUE KEY uk_user_id (user_id)`，在 `user_identities` 表建立 `KEY idx_user_id (user_id)`。
3. **字符串枚举与生命周期策略**：
   - 所有枚举列统一使用 `VARCHAR(32)` 字符串存储（如 `status` 取 `'active'` / `'disabled'`，`provider` 取 `'feishu'` / `'wechat'`），提升可读性与跨系统演进安全性。
   - 本期用户主档仅支持查询与创建，不提供删除接口，不引入 `deleted_at` 冗余软删除字段；账号停用与封禁语义通过 `users.status = 'disabled'` 表达。用户外部服务凭据记录（`user_credentials`）在解绑时执行幂等物理删除。
   - 外部服务密钥（如微信读书 Skill 密钥）采用服务端 AES-256-GCM 加密存储（主密钥由配置项 `user.secret_key` / 环境变量 `USER_SECRET_KEY` 注入，经 SHA-256 派生为 32 字节密钥），数据库仅落盘密文（`secret_ciphertext`）与脱敏展示摘要（`secret_mask`），严禁存储或向外回传明文密钥。
   - 绑定或更换外部服务密钥落盘前，应用层必须通过 `domain/user.CredentialVerifier` 端口向对应上游网关发起实时连通性校验（如微信读书 Agent Gateway `/user/notebooks` 最小探测），仅在鉴权通过后方可执行加密持久化；基础设施层校验适配器严禁自动跟随 3xx 重定向或在日志中输出明文密钥。
   - 为支撑其他领域（如 `reading` 定时同步个人阅读进度）在严守跨应用层隔离的前提下批量获取已绑定用户的外部服务凭据，`domain/user` 提供内部只读领域方法 `ListActiveCredentialsByProvider(ctx, provider)`，仅查询 `users.status = 'active'` 且绑定了目标渠道的凭据并在服务端内存中按需解密还原 `Secret`。
4. **存储与事务策略**：
   - 核心持久化介质为 MySQL（`InnoDB` 引擎、`utf8mb4` 字符集、`utf8mb4_unicode_ci` 排序规则）。
   - 不使用数据库物理 `FOREIGN KEY` 约束；`users` 与 `user_identities` 同属 `User` 聚合根，双表原子写入与异常回滚由 `infrastructure/mysql.UserRepository.Create` 在基础设施层内部自行通过数据库事务消化。
   - 个人偏好配置（`user_preferences`）采用单行按用户维度存储有序 JSON 数组：`quick_links_json` 与 `search_engines_json` 均允许为 `NULL`，用于精确区分**未自定义（`NULL`，客户端回退系统默认预设）**与**已自定义**（其中快捷入口允许显式清空为 `[]`，搜索引擎至少保留 1 项）；用户触发「恢复默认」时将对应列置为 `NULL`（或当两列均为 `NULL` 时幂等清理行记录）。
   - 表结构通过显式 SQL 建表脚本 [000001_create_tables.sql](../../backend/migrations/000001_create_tables.sql) 管理，严禁在生产运行时调用 GORM `AutoMigrate`。

---

## 三、 实体与分层数据模型详解

> [!IMPORTANT]
> **三层模型正交隔离原则**：
> 持久层对象（DO）仅存于 `infrastructure/mysql` 包内且不可导出；领域对象（Domain Object）位于 `domain/user`，不携带任何 `gorm` 或 `json` 序列化标签；对外/跨领域对象（DTO / VO）严禁直接暴露聚合实体、内部自增 `id` 或敏感底层身份字段。

### 3.1 聚合根：`User`（系统用户）

#### (1) 实体对象 (Data Object - DO)

归属位置：`backend/src/infrastructure/mysql/user_model.go`（包内私有结构体 `userDO`，映射物理表 `users`）。严禁包含 `Identities` 集合字段。

| 字段名 | Go 类型 | 数据列类型 | 索引 / 约束 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `ID` | `uint64` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 内部物理自增主键 |
| `UserID` | `string` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_user_id` | 系统对外唯一用户标识（雪花字符串） |
| `DisplayName` | `string` | `VARCHAR(128)` | `NOT NULL` | 用户展示昵称 |
| `AvatarURL` | `string` | `VARCHAR(512)` | `NOT NULL DEFAULT ''` | 头像地址 |
| `Email` | `string` | `VARCHAR(255)` | `NOT NULL DEFAULT ''` | 联系邮箱 |
| `Status` | `string` | `VARCHAR(32)` | `NOT NULL DEFAULT 'active'` | 账号状态字符串枚举（`active` 正常，`disabled` 禁用） |
| `CreatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 创建时间 |
| `UpdatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 更新时间 |

#### (2) 上下文对象 (Domain Object)

归属位置：`backend/src/domain/user/entity.go`（聚合根 `User`）。承载主档属性与第三方身份子实体集合，内置领域不变式校验（`Validate()`）与状态判定（`IsActive()`、`IsDisabled()`）。

| 字段名 | Go 类型 | 来源 / 层级演变 | 领域不变式与说明 |
| :--- | :--- | :--- | :--- |
| `ID` | `uint64` | 映射自 `userDO.ID` | 新建落库前为 `0`，持久化后由数据库自增回填 |
| `UserID` | `string` | 映射自 `userDO.UserID` | 必填，非空且不含空白/控制字符，长度 `<= 64` |
| `DisplayName` | `string` | 映射自 `userDO.DisplayName` | 必填（构造时自动 Trim），字符长度 `<= 128` |
| `AvatarURL` | `string` | 映射自 `userDO.AvatarURL` | 选填（构造时自动 Trim），字符长度 `<= 512` |
| `Email` | `string` | 映射自 `userDO.Email` | 选填（构造时自动 Trim），字符长度 `<= 255` |
| `Status` | `Status` (`string`) | 强类型字符串枚举映射 | 必须满足 `Status.IsValid()`：`StatusActive("active")` 或 `StatusDisabled("disabled")` |
| `Identities` | `[]Identity` | **领域层聚合装配** | 当前用户关联的第三方身份绑定子实体集合，校验时要求每个元素 `UserID == User.UserID` 且自身合法 |
| `Credentials` | `[]Credential` | **领域层聚合装配** | 当前用户绑定的外部服务凭据子实体集合（如 `weread`），校验时要求每个元素 `UserID == User.UserID`、同用户下 `Provider` 不重复且自身合法；配置加密主密钥时由领域服务加载时自动解密还原 `Secret` |
| `Preferences` | `Preferences` | **领域层聚合装配** | 当前用户的个人偏好配置值对象（包含可选的 `QuickLinks` 与 `SearchEngines` 有序列表）；各自为 `nil` 时表示未自定义 |
| `CreatedAt` | `time.Time` | 映射自 `userDO.CreatedAt` | 必填，非零值（统一 UTC） |
| `UpdatedAt` | `time.Time` | 映射自 `userDO.UpdatedAt` | 必填，非零值（统一 UTC） |

#### (3) 前端视图对象 (VO)

`user` 领域通过 `GET /api/users/me` 返回当前登录用户的最小展示视图模型 `CurrentUserView`（详见 [user_api.md](../08_api_specification/user_api.md)），在 `application/auth.AuthenticatedUser` 基础展示字段之上扩展了微信读书脱敏绑定摘要（`weread`）与个人偏好配置（`preferences`）：

| 对象 | 字段名 | 类型 | 来源 / 层级演变 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `application/user.CurrentUserView`（前端 VO） | `id`, `name`, `provider`, `avatarUrl`, `email`, `weread`, `preferences` | `string` / `Provider` / `WeReadBindingView` / `UserPreferencesView` | 组合 `User.UserID`（作为 `id`）、主档资料、当前会话 `Provider`、微信读书脱敏绑定摘要（`bound`、`keyMask`、`updatedAt`）与用户偏好配置（`quickLinks`、`searchEngines`） | 与前端 `entities/user` 视图模型对齐，不含物理 `id`、`status`、任何第三方身份 ID 及微信读书明文/密文密钥 |
| `application/auth.AuthenticatedUser`（认证回调内部视图） | `id`, `name`, `provider`, `avatarUrl`, `email` | `string` / `Provider` | 组合登录建档后的用户主档资料与当前会话 `Provider` | 用于认证流转内部表达，不含敏感底层身份字段 |

---

### 3.2 子实体：`Identity`（第三方身份绑定）

#### (1) 实体对象 (Data Object - DO)

归属位置：`backend/src/infrastructure/mysql/user_model.go`（包内私有结构体 `userIdentityDO`，映射物理表 `user_identities`）。

| 字段名 | Go 类型 | 数据列类型 | 索引 / 约束 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `ID` | `uint64` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 绑定记录自增主键 |
| `UserID` | `string` | `VARCHAR(64)` | `NOT NULL`, `KEY idx_user_id` | 关联 `users.user_id` |
| `Provider` | `string` | `VARCHAR(32)` | `NOT NULL`, `UNIQUE KEY uk_provider_open_id` | 第三方渠道字符串枚举（`feishu` / `wechat`） |
| `ProviderOpenID` | `string` | `VARCHAR(128)` | `NOT NULL`, `UNIQUE KEY uk_provider_open_id` | 第三方渠道 `open_id` |
| `ProviderUnionID` | `string` | `VARCHAR(128)` | `NOT NULL DEFAULT ''` | 第三方渠道 `union_id` |
| `ProviderTenantKey` | `string` | `VARCHAR(128)` | `NOT NULL DEFAULT ''` | 第三方租户标识 |
| `CreatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 首次绑定时间 |
| `UpdatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 最近同步时间 |

#### (2) 上下文对象 (Domain Object)

归属位置：`backend/src/domain/user/entity.go`（子实体 `Identity`）。

| 字段名 | Go 类型 | 来源 / 层级演变 | 领域不变式与说明 |
| :--- | :--- | :--- | :--- |
| `ID` | `uint64` | 映射自 `userIdentityDO.ID` | 新建落库前为 `0`，入库后由数据库自增回填 |
| `UserID` | `string` | 映射自 `userIdentityDO.UserID` | 必填，非空且不含空白/控制字符，长度 `<= 64` |
| `Provider` | `commonauth.Provider` | 强类型字符串枚举映射 | 必须满足 `Provider.IsValid()` |
| `OpenID` | `string` | 映射自 `userIdentityDO.ProviderOpenID` | 必填，非空且不含空白/控制字符，长度 `<= 128` |
| `UnionID` | `string` | 映射自 `userIdentityDO.ProviderUnionID` | 选填（Trim），长度 `<= 128` |
| `TenantKey` | `string` | 映射自 `userIdentityDO.ProviderTenantKey` | 选填（Trim），长度 `<= 128` |
| `CreatedAt` | `time.Time` | 映射自 `userIdentityDO.CreatedAt` | 必填，非零值（UTC） |
| `UpdatedAt` | `time.Time` | 映射自 `userIdentityDO.UpdatedAt` | 必填，非零值（UTC） |

#### (3) 前端视图对象 (VO)

> [!WARNING]
> **零前端暴露约束**：`Identity` 为纯服务端内部安全实体，严禁构造对应的前端 VO，亦不得向前端接口或客户端存储输出 `OpenID`、`UnionID`、`TenantKey` 中的任何字段。

---

### 3.3 通用子实体：`Credential`（外部服务凭据绑定）

#### (1) 实体对象 (Data Object - DO)

归属位置：`backend/src/infrastructure/mysql/user_credential_model.go`（包内私有结构体 `userCredentialDO`，映射物理表 `user_credentials`）。

| 字段名 | Go 类型 | 数据列类型 | 索引 / 约束 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `ID` | `uint64` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 凭据绑定自增主键 |
| `UserID` | `string` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_user_provider` | 关联 `users.user_id`（最左前缀直接服务按 `user_id` 查询） |
| `Provider` | `string` | `VARCHAR(32)` | `NOT NULL`, `UNIQUE KEY uk_user_provider`, `KEY idx_provider_id` | 外部服务枚举（本期支持 `weread`）；联合索引 `(provider, id)` 支撑按渠道批量同步查询 |
| `SecretCiphertext` | `string` | `VARCHAR(512)` | `NOT NULL` | AES-256-GCM 加密后的 Base64URL 密文 |
| `SecretMask` | `string` | `VARCHAR(64)` | `NOT NULL` | 脱敏展示摘要（如 `wrk-••••••••a1b2`） |
| `CreatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 首次绑定时间（UTC） |
| `UpdatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

#### (2) 上下文对象 (Domain Object)

归属位置：`backend/src/domain/user/credential_entity.go`（子实体 `Credential` 与强类型枚举 `CredentialProvider`）。按 `Provider` 内置密钥格式校验（`ValidateCredentialSecret`，如 `weread` 校验 `wrk-` 前缀、长度 `8..256`、禁空白与控制字符）与脱敏摘要生成（`MaskCredentialSecret`）。

| 字段名 | Go 类型 | 来源 / 层级演变 | 领域不变式与说明 |
| :--- | :--- | :--- | :--- |
| `ID` | `uint64` | 映射自 `userCredentialDO.ID` | 新建落库前为 `0`，入库后由数据库自增回填 |
| `UserID` | `string` | 映射自 `userCredentialDO.UserID` | 必填，非空且不含空白/控制字符，长度 `<= 64` |
| `Provider` | `CredentialProvider` (`string`) | 强类型字符串枚举映射 | 必须满足 `Provider.IsValid()`（本期 `weread`） |
| `SecretCiphertext` | `string` | 由领域层调用 `utils.EncryptAESGCM` 加密生成 | 必填，非空且不含空白/控制字符，长度 `<= 512` |
| `SecretMask` | `string` | 由 `MaskCredentialSecret` 生成 | 必填，非空且长度 `<= 64` |
| `Secret` | `string` | 领域服务加载聚合根时按需解密还原 | 仅限服务端内存流转，不落库、不对外序列化 |
| `CreatedAt` | `time.Time` | 映射自 `userCredentialDO.CreatedAt` | 必填，非零值（UTC） |
| `UpdatedAt` | `time.Time` | 映射自 `userCredentialDO.UpdatedAt` | 必填，非零值（UTC） |

#### (3) 前端视图对象 (VO)

`application/user.WeReadBindingView` 从聚合根 `User.Credential(CredentialProviderWeRead)` 提取最小脱敏状态，严禁输出 `SecretCiphertext` 或 `Secret`：

| 字段名 | Go 类型 | JSON 字段 | 说明 |
| :--- | :--- | :--- | :--- |
| `Bound` | `bool` | `bound` | 当前用户是否已绑定微信读书密钥 |
| `KeyMask` | `string` | `keyMask,omitempty` | 脱敏展示摘要（如 `wrk-••••••••a1b2`），未绑定时省略 |
| `UpdatedAt` | `string` | `updatedAt,omitempty` | 最近更新时间（RFC3339 UTC），未绑定时省略 |

---

### 3.4 值对象：`Preferences`（用户个人偏好：快捷入口与搜索引擎）

#### (1) 实体对象 (Data Object - DO)

归属位置：`backend/src/infrastructure/mysql/user_preference_model.go`（包内私有结构体 `userPreferenceDO`，映射物理表 `user_preferences`）。

| 字段名 | Go 类型 | 数据列类型 | 索引 / 约束 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `ID` | `uint64` | `BIGINT UNSIGNED` | `PRIMARY KEY AUTO_INCREMENT` | 偏好记录自增主键 |
| `UserID` | `string` | `VARCHAR(64)` | `NOT NULL`, `UNIQUE KEY uk_user_id` | 关联 `users.user_id` |
| `QuickLinksJSON` | `*string` | `JSON` | `NULL` | 快捷入口有序数组 JSON；`NULL` 表示未自定义（使用系统默认） |
| `SearchEnginesJSON` | `*string` | `JSON` | `NULL` | 搜索引擎有序数组 JSON；`NULL` 表示未自定义（使用系统默认） |
| `CreatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 首次创建时间（UTC） |
| `UpdatedAt` | `time.Time` | `DATETIME(3)` | `NOT NULL` | 最近更新时间（UTC） |

#### (2) 上下文对象 (Domain Object)

归属位置：`backend/src/domain/user/preference_entity.go`（值对象 `Preferences`、`QuickLink`、`SearchEngine`）。

- **`Preferences`**：
  - `QuickLinks *[]QuickLink`：`nil` 表示未自定义；非 `nil` 时长度 `0..12`，列表内 `ID` 唯一，元素按顺序即为前端展示顺序。
  - `SearchEngines *[]SearchEngine`：`nil` 表示未自定义；非 `nil` 时长度 `1..8`（至少保留 1 项），列表内 `ID` 唯一，第 1 项即默认首选引擎。

- **`QuickLink` 字段与领域不变式**：

| 字段名 | Go 类型 | 领域不变式与说明 |
| :--- | :--- | :--- |
| `ID` | `string` | 必填（Trim），长度 `1..64`，仅允许 ASCII 字母、数字、`-`、`_`，列表内不可重复（内置项沿用 `bilibili` / `yhdm` / `weread`） |
| `Name` | `string` | 必填（Trim），字符长度 `1..32`，不含控制字符 |
| `URL` | `string` | 必填（Trim），长度 `<= 512`，必须为合法 `http://` 或 `https://` URL 且包含非空 Host，不含控制字符 |

- **`SearchEngine` 字段与领域不变式**：

| 字段名 | Go 类型 | 领域不变式与说明 |
| :--- | :--- | :--- |
| `ID` | `string` | 必填（Trim），长度 `1..64`，仅允许 ASCII 字母、数字、`-`、`_`，列表内不可重复（内置项沿用 `baidu` / `bing` / `google` / `github` / `zhihu` / `bilibili`） |
| `Name` | `string` | 必填（Trim），字符长度 `1..32`，不含控制字符 |
| `SearchURLTemplate` | `string` | 必填（Trim），长度 `<= 512`，必须包含 `{query}` 占位符，将 `{query}` 替换为测试词后必须为合法 `http://` 或 `https://` URL 且包含非空 Host，不含控制字符 |
| `Placeholder` | `string` | 选填（Trim），字符长度 `0..80`，不含控制字符；为空时客户端回退为 `使用 {name} 搜索...` |

#### (3) 前端视图对象 (VO)

`application/user.UserPreferencesView`、`QuickLinkView`、`SearchEngineView`：

| 对象 | 字段名 | Go 类型 | JSON 字段 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `UserPreferencesView` | `QuickLinks` | `*[]QuickLinkView` | `quickLinks,omitempty` | 自定义快捷入口有序数组；未自定义时省略，主动清空时返回 `[]` |
| `UserPreferencesView` | `SearchEngines` | `*[]SearchEngineView` | `searchEngines,omitempty` | 自定义搜索引擎有序数组；未自定义时省略 |
| `QuickLinkView` | `ID`, `Name`, `URL` | `string` | `id`, `name`, `url` | 单条快捷入口视图 |
| `SearchEngineView` | `ID`, `Name`, `SearchURLTemplate`, `Placeholder` | `string` | `id`, `name`, `searchUrlTemplate`, `placeholder,omitempty` | 单条搜索引擎视图 |

---

## 四、 物理数据库建表脚本 (MySQL DDL)

与建表脚本 [000001_create_tables.sql](../../backend/migrations/000001_create_tables.sql) 严格一致：

```sql
CREATE TABLE IF NOT EXISTS users (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '内部自增主键',
    user_id      VARCHAR(64)     NOT NULL COMMENT '系统对外唯一用户ID（雪花算法字符串）',
    display_name VARCHAR(128)    NOT NULL COMMENT '用户展示昵称',
    avatar_url   VARCHAR(512)    NOT NULL DEFAULT '' COMMENT '头像地址',
    email        VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '联系邮箱',
    status       VARCHAR(32)     NOT NULL DEFAULT 'active' COMMENT '账号状态枚举：active正常，disabled禁用',
    created_at   DATETIME(3)     NOT NULL COMMENT '创建时间',
    updated_at   DATETIME(3)     NOT NULL COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统用户主表';

CREATE TABLE IF NOT EXISTS user_identities (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '绑定记录自增主键',
    user_id             VARCHAR(64)     NOT NULL COMMENT '关联 users.user_id',
    provider            VARCHAR(32)     NOT NULL COMMENT '第三方渠道枚举：feishu、wechat',
    provider_open_id    VARCHAR(128)    NOT NULL COMMENT '第三方渠道 open_id',
    provider_union_id   VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '第三方渠道 union_id',
    provider_tenant_key VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '第三方租户标识',
    created_at          DATETIME(3)     NOT NULL COMMENT '首次绑定时间',
    updated_at          DATETIME(3)     NOT NULL COMMENT '最近同步时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_provider_open_id (provider, provider_open_id),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='第三方身份绑定表';

CREATE TABLE IF NOT EXISTS user_credentials (
    id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '凭据绑定自增主键',
    user_id           VARCHAR(64)     NOT NULL COMMENT '关联 users.user_id',
    provider          VARCHAR(32)     NOT NULL COMMENT '外部服务枚举：weread 等',
    secret_ciphertext VARCHAR(512)    NOT NULL COMMENT '密钥 AES-256-GCM 密文（Base64URL）',
    secret_mask       VARCHAR(64)     NOT NULL COMMENT '脱敏展示摘要（如 wrk-••••••••a1b2）',
    created_at        DATETIME(3)     NOT NULL COMMENT '首次绑定时间',
    updated_at        DATETIME(3)     NOT NULL COMMENT '最近更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_provider (user_id, provider),
    KEY idx_provider_id (provider, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户外部服务凭据绑定表';

CREATE TABLE IF NOT EXISTS user_preferences (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '偏好配置自增主键',
    user_id             VARCHAR(64)     NOT NULL COMMENT '关联 users.user_id',
    quick_links_json    JSON            NULL COMMENT '快捷入口有序配置数组；NULL 表示未自定义（使用系统默认）',
    search_engines_json JSON            NULL COMMENT '搜索引擎有序配置数组；NULL 表示未自定义（使用系统默认）',
    created_at          DATETIME(3)     NOT NULL COMMENT '首次创建时间',
    updated_at          DATETIME(3)     NOT NULL COMMENT '最近更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户个人偏好配置表';

CREATE TABLE IF NOT EXISTS user_configs (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户配置自增主键',
    user_id     VARCHAR(64)     NOT NULL COMMENT '关联 users.user_id',
    config_key  VARCHAR(64)     NOT NULL COMMENT '配置项标识（如 reading.connector.weread_import）',
    enabled     TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否启用（0关闭，1开启）',
    config_json JSON            NULL     COMMENT '配置项结构化参数（按 config_key 强类型校验）',
    created_at  DATETIME(3)     NOT NULL COMMENT '首次创建时间（UTC）',
    updated_at  DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_config_key (user_id, config_key),
    KEY idx_key_enabled_id (config_key, enabled, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户通用配置表';
```
