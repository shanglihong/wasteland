-- 000001_create_users_tables.sql
-- 初始化用户域核心持久化表：users（系统用户主表）与 user_identities（第三方身份绑定表）。
-- 约束：
-- 1. 主键 id 统一使用自增 BIGINT UNSIGNED；系统对外业务用户标识使用雪花算法字段 user_id。
-- 2. 所有枚举字段（status、provider）统一采用 VARCHAR 字符串。
-- 3. 不使用物理外键，由用户仓储层在单聚合写入事务内原子保障双表一致性。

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
