-- 000006_create_reading_book_concepts_table.sql
-- 新增书籍核心概念表：reading_book_concepts。
-- 约束：
-- 1. 主键 id 统一使用自增 BIGINT UNSIGNED，业务唯一标识 concept_id 使用 Snowflake VARCHAR(64)。
-- 2. 不使用物理外键，由应用/仓储事务保证移除书籍时级联硬删除。
-- 3. uk_book_name (book_id, name) 在 utf8mb4_unicode_ci 下天然保证同本书内概念名称忽略大小写唯一。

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
