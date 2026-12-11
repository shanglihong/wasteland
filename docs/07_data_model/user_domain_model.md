# Wasteland User 领域数据模型与领域驱动设计规范

本文档遵循 DDD（领域驱动设计）原则与三层模型隔离规范，定义 Wasteland 后端 `user` 限界上下文的数据模型、持久化表结构与跨层对象映射契约。本规范与 [auth_entities.md](./auth_entities.md) 中的前端认证展示模型保持对齐，并作为后端持久层、领域层与应用层开发的唯一真理之源。

---

## 一、 领域限界上下文 (Bounded Contexts)

### 1.1 上下文定位与职责划分

| 限界上下文 | 领域类型 | 聚合根 | 核心职责 | 本期范围 |
| :--- | :--- | :--- | :--- | :--- |
| **`user`（用户域）** | 支撑域 | `User` | 维护系统内部用户主档与第三方身份绑定关系，保障业务 `user_id` 全局唯一性与第三方身份绑定唯一性 | 仅提供内部查询（按 `user_id`、按第三方身份）与创建能力；不暴露对外 HTTP API |
| **`auth`（认证域）** | 支撑域 | `Session` | 负责第三方 OAuth 扫码换票、会话签发、鉴权与注销 | 飞书扫码登录回调接入 `user` 域完成身份匹配或建档；`GET /api/auth/me` 暂维持 Redis 会话快照读取 |

### 1.2 上下文依赖边界

```mermaid
flowchart LR
    AppAuth["application/auth"] -->|跨领域编排| DomainAuth["domain/auth"]
    AppAuth -->|跨领域编排| DomainUser["domain/user"]
    AppUser["application/user"] -->|用例编排| DomainUser
    InfraMySQL["infrastructure/mysql (UserRepository)"] -.实现 Repository 并内部消化聚合事务.-> DomainUser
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
   - 本期仅支持查询与创建，不提供删除接口，不引入 `deleted_at` 冗余软删除字段；账号停用与封禁语义通过 `users.status = 'disabled'` 表达。
4. **存储与事务策略**：
   - 核心持久化介质为 MySQL（`InnoDB` 引擎、`utf8mb4` 字符集、`utf8mb4_unicode_ci` 排序规则）。
   - 不使用数据库物理 `FOREIGN KEY` 约束；`users` 与 `user_identities` 同属 `User` 聚合根，双表原子写入与异常回滚由 `infrastructure/mysql.UserRepository.Create` 在基础设施层内部自行通过数据库事务消化。
   - 表结构通过显式 SQL 迁移脚本 [000001_create_users_tables.sql](../../backend/migrations/000001_create_users_tables.sql) 管理，严禁在生产运行时调用 GORM `AutoMigrate`。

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
| `CreatedAt` | `time.Time` | 映射自 `userDO.CreatedAt` | 必填，非零值（统一 UTC） |
| `UpdatedAt` | `time.Time` | 映射自 `userDO.UpdatedAt` | 必填，非零值（统一 UTC） |

#### (3) 应用契约对象与前端视图对象 (DTO / VO)

本期 `user` 领域不对外暴露 HTTP 接口，但向 `application/auth` 等同级应用服务提供只读 DTO `UserDTO`，并由 `application/auth` 映射为面向前端的 `AuthenticatedUser` VO（详见 [auth_feishu_api.md](../08_api_specification/auth_feishu_api.md)）。

| 对象 | 字段名 | 类型 | 来源 / 层级演变 | 说明 |
| :--- | :--- | :--- | :--- | :--- |
| `application/user.UserDTO`（内部契约） | `UserID` | `string` | 透传 `User.UserID` | 系统业务唯一用户标识（不暴露物理自增 `ID`） |
| `application/user.UserDTO`（内部契约） | `DisplayName` | `string` | 透传 `User.DisplayName` | 用户展示昵称 |
| `application/user.UserDTO`（内部契约） | `AvatarURL` | `string` | 透传 `User.AvatarURL` | 头像地址 |
| `application/user.UserDTO`（内部契约） | `Email` | `string` | 透传 `User.Email` | 联系邮箱 |
| `application/user.UserDTO`（内部契约） | `Status` | `string` | 映射 `User.Status` | 账号状态字符串（`active` / `disabled`），配套提供 `IsActive()` 方法，避免其他上下文直接依赖 `domain/user` |
| `application/user.UserDTO`（内部契约） | `CreatedAt` / `UpdatedAt` | `time.Time` | 透传 `User` 时间戳 | 审计时间戳；**刻意剔除物理 `ID` 与 `Identities` 集合，防止内部主键与敏感第三方 ID 外泄** |
| `application/auth.AuthenticatedUser`（前端 VO） | `id`, `name`, `provider`, `avatarUrl`, `email` | `string` / `Provider` | 组合 `UserDTO.UserID`（作为 `id`）与当前登录渠道 `Provider` | 与前端 `entities/user` 模型保持 100% 一致，不含物理 `id`、`status` 及任何第三方身份 ID |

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

## 四、 物理数据库建表脚本 (MySQL DDL)

与迁移脚本 [000001_create_users_tables.sql](../../backend/migrations/000001_create_users_tables.sql) 严格一致：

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
```
