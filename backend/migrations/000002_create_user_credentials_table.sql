-- 000002_create_user_credentials_table.sql
-- 新增用户外部服务凭据绑定表：user_credentials（如微信读书 Skill 密钥）。
-- 约束：
-- 1. 主键 id 统一使用自增 BIGINT UNSIGNED；通过 (user_id, provider) 唯一键保障单用户同渠道唯一绑定，同时最左前缀直接服务按 user_id 查询。
-- 2. 所有枚举字段（provider）统一采用 VARCHAR 字符串。
-- 3. 仅落盘 AES-256-GCM 密文与脱敏摘要，严禁存储明文密钥；不使用物理外键。

CREATE TABLE IF NOT EXISTS user_credentials (
    id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '凭据绑定自增主键',
    user_id           VARCHAR(64)     NOT NULL COMMENT '关联 users.user_id',
    provider          VARCHAR(32)     NOT NULL COMMENT '外部服务枚举：weread 等',
    secret_ciphertext VARCHAR(512)    NOT NULL COMMENT '密钥 AES-256-GCM 密文（Base64URL）',
    secret_mask       VARCHAR(64)     NOT NULL COMMENT '脱敏展示摘要（如 wrk-••••••••a1b2）',
    created_at        DATETIME(3)     NOT NULL COMMENT '首次绑定时间',
    updated_at        DATETIME(3)     NOT NULL COMMENT '最近更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_provider (user_id, provider)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户外部服务凭据绑定表';
