-- 000001_create_tables.sql
-- Wasteland 全量初始化建表脚本（用户域 + 阅读域，共 8 张表）。
-- 通用约束：
-- 1. 主键 id 统一使用自增 BIGINT UNSIGNED；对外业务唯一标识（user_id / book_id / tag_id / concept_id）使用 Snowflake VARCHAR(64)。
-- 2. 所有枚举字段统一采用 VARCHAR 字符串，不使用物理外键，由仓储事务与应用/领域层保障一致性。
-- 3. 时间字段统一采用 UTC DATETIME(3)；reading_books.last_read_at 不存 NULL，默认 Unix 零点表示尚未翻开阅读。

-- ============================================================================
-- 一、 用户域（users / user_identities / user_credentials / user_preferences / user_configs）
-- ============================================================================

CREATE TABLE IF NOT EXISTS users (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '内部自增主键',
    user_id      VARCHAR(64)     NOT NULL COMMENT '系统对外唯一用户ID（雪花算法字符串）',
    display_name VARCHAR(128)    NOT NULL COMMENT '用户展示昵称',
    avatar_url   VARCHAR(512)    NOT NULL DEFAULT '' COMMENT '头像地址',
    email        VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '联系邮箱',
    status       VARCHAR(32)     NOT NULL DEFAULT 'active' COMMENT '账号状态枚举：active正常，disabled禁用',
    created_at   DATETIME(3)     NOT NULL COMMENT '创建时间（UTC）',
    updated_at   DATETIME(3)     NOT NULL COMMENT '更新时间（UTC）',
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
    created_at          DATETIME(3)     NOT NULL COMMENT '首次绑定时间（UTC）',
    updated_at          DATETIME(3)     NOT NULL COMMENT '最近同步时间（UTC）',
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
    created_at        DATETIME(3)     NOT NULL COMMENT '首次绑定时间（UTC）',
    updated_at        DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_provider (user_id, provider),
    KEY idx_provider_id (provider, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户外部服务凭据绑定表';

CREATE TABLE IF NOT EXISTS user_preferences (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '偏好配置自增主键',
    user_id             VARCHAR(64)     NOT NULL COMMENT '关联 users.user_id',
    quick_links_json    JSON            NULL COMMENT '快捷入口有序配置数组；NULL 表示未自定义（使用系统默认）',
    search_engines_json JSON            NULL COMMENT '搜索引擎有序配置数组；NULL 表示未自定义（使用系统默认）',
    created_at          DATETIME(3)     NOT NULL COMMENT '首次创建时间（UTC）',
    updated_at          DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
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

-- ============================================================================
-- 二、 阅读域（reading_books / reading_tags / reading_book_tags / reading_book_concepts / reading_book_mindmaps）
-- ============================================================================

CREATE TABLE IF NOT EXISTS reading_books (
    id             BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT COMMENT '书架书籍自增主键',
    book_id        VARCHAR(64)      NOT NULL COMMENT 'Wasteland 书架业务唯一 ID（Snowflake）',
    user_id        VARCHAR(64)      NOT NULL COMMENT '所属用户业务 ID（users.user_id）',
    source         VARCHAR(32)      NOT NULL DEFAULT 'weread' COMMENT '书籍外部来源：weread',
    source_book_id VARCHAR(64)      NOT NULL COMMENT '外部来源书籍唯一 ID（微信读书 bookId）',
    title          VARCHAR(255)     NOT NULL COMMENT '书名',
    author         VARCHAR(255)     NOT NULL DEFAULT '' COMMENT '作者',
    cover          VARCHAR(512)     NOT NULL DEFAULT '' COMMENT '封面图片链接',
    genre          VARCHAR(64)      NOT NULL DEFAULT '' COMMENT '题材短标签',
    url            VARCHAR(512)     NOT NULL COMMENT '外部阅读直达链接',
    reading_goal   VARCHAR(500)     NOT NULL COMMENT '阅读目标/动机（必填）',
    progress       TINYINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '阅读进度百分比（0..100）',
    last_read_at   DATETIME(3)      NOT NULL DEFAULT '1970-01-01 00:00:00.000' COMMENT '最近阅读时间（UTC；Unix 零点表示未翻开）',
    source_status  VARCHAR(16)      NOT NULL DEFAULT 'reading' COMMENT '外部来源侧阅读状态：reading / finished',
    shelf_status   VARCHAR(16)      NOT NULL DEFAULT 'reading' COMMENT '书架伴读状态：reading / finished',
    created_at     DATETIME(3)      NOT NULL COMMENT '入架时间（UTC）',
    updated_at     DATETIME(3)      NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_book_id (book_id),
    UNIQUE KEY uk_user_source_book (user_id, source, source_book_id),
    KEY idx_user_shelf_status (user_id, shelf_status, last_read_at, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='个人书架书籍表';

CREATE TABLE IF NOT EXISTS reading_tags (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '标签自增主键',
    tag_id     VARCHAR(64)     NOT NULL COMMENT '书架标签业务唯一 ID（Snowflake）',
    user_id    VARCHAR(64)     NOT NULL COMMENT '所属用户业务 ID（users.user_id）',
    name       VARCHAR(64)     NOT NULL COMMENT '标签名称（1..24 字符）',
    created_at DATETIME(3)     NOT NULL COMMENT '创建时间（UTC）',
    updated_at DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_tag_id (tag_id),
    UNIQUE KEY uk_user_name (user_id, name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户自定义书架标签表';

CREATE TABLE IF NOT EXISTS reading_book_tags (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '关联自增主键',
    book_id    VARCHAR(64)     NOT NULL COMMENT '关联 reading_books.book_id',
    tag_id     VARCHAR(64)     NOT NULL COMMENT '关联 reading_tags.tag_id',
    created_at DATETIME(3)     NOT NULL COMMENT '关联创建时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_book_tag (book_id, tag_id),
    KEY idx_tag_id (tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='书架书籍与标签多对多关联表';

CREATE TABLE IF NOT EXISTS reading_book_concepts (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '核心概念自增主键',
    concept_id  VARCHAR(64)     NOT NULL COMMENT '核心概念业务唯一 ID（Snowflake）',
    book_id     VARCHAR(64)     NOT NULL COMMENT '关联 reading_books.book_id',
    user_id     VARCHAR(64)     NOT NULL COMMENT '所属用户业务 ID（users.user_id）',
    name        VARCHAR(64)     NOT NULL COMMENT '概念名称（1..30 字符，同书唯一）',
    description VARCHAR(512)    NOT NULL DEFAULT '' COMMENT '概念说明（选填，0..300 字符）',
    created_at  DATETIME(3)     NOT NULL COMMENT '创建时间（UTC）',
    updated_at  DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_concept_id (concept_id),
    UNIQUE KEY uk_book_name (book_id, name),
    KEY idx_user_book_created (user_id, book_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='书籍核心概念表';

CREATE TABLE IF NOT EXISTS reading_book_mindmaps (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '思维导图自增主键',
    book_id    VARCHAR(64)     NOT NULL COMMENT '关联 reading_books.book_id（一书一图）',
    user_id    VARCHAR(64)     NOT NULL COMMENT '所属用户业务 ID（users.user_id）',
    version    INT UNSIGNED    NOT NULL DEFAULT 1 COMMENT '乐观锁版本号（每次保存递增）',
    node_count INT UNSIGNED    NOT NULL DEFAULT 1 COMMENT '导图节点总数',
    data_json  JSON            NOT NULL COMMENT '清洗后的 mind-elixir 树形 JSON',
    created_at DATETIME(3)     NOT NULL COMMENT '首次创建时间（UTC）',
    updated_at DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_book_id (book_id),
    KEY idx_user_updated (user_id, updated_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='书籍全局思维导图表';
