-- 000002_create_reading_book_mindmaps_table.sql
-- 增量新增书籍全局思维导图表：reading_book_mindmaps（一书一图，整树存清洗后的 mind-elixir JSON，乐观锁 version 防多端覆盖）。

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
