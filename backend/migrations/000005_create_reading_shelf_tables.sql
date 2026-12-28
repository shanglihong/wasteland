-- 000005_create_reading_shelf_tables.sql
-- 新增个人书架管理三张表：reading_books、reading_tags、reading_book_tags。
-- 约束：
-- 1. 主键 id 统一使用自增 BIGINT UNSIGNED，业务唯一标识（book_id / tag_id）使用 Snowflake VARCHAR(64)。
-- 2. 所有枚举字段（source / weread_status / shelf_status）统一采用 VARCHAR 字符串，不使用物理外键。
-- 3. last_read_at 不存 NULL，默认 Unix 零点 '1970-01-01 00:00:00.000' 表示尚未翻开阅读，便于联合索引有序扫描。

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
    weread_status  VARCHAR(16)      NOT NULL DEFAULT 'reading' COMMENT '微信读书侧状态：reading / finished',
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
