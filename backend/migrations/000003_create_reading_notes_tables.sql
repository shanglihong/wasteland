-- 000003_create_reading_notes_tables.sql
-- 增量新增单书碎片笔记体系 4 张表：
-- 1. reading_note_folders：书籍碎片目录表（支持按 source_chapter_ref 精准落位）
-- 2. reading_note_headings：碎片目录内一二级标题表
-- 3. reading_notes：书籍碎片笔记主表（软删墓碑 + uk_book_source_ref 增量去重防复活）
-- 4. reading_note_mindmap_links：碎片笔记与思维导图节点关联表

CREATE TABLE IF NOT EXISTS reading_note_folders (
    id                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '碎片目录自增主键',
    folder_id          VARCHAR(64)     NOT NULL COMMENT '碎片目录业务唯一 ID（Snowflake）',
    book_id            VARCHAR(64)     NOT NULL COMMENT '关联 reading_books.book_id',
    user_id            VARCHAR(64)     NOT NULL COMMENT '所属用户业务 ID（users.user_id）',
    name               VARCHAR(64)     NOT NULL COMMENT '目录名称（业务限制 1~40 字符，同书唯一）',
    source_chapter_ref VARCHAR(128)    NULL DEFAULT NULL COMMENT '外部导入源章节唯一标识（如 weread:<chapterUid>，手动目录为 NULL）',
    sort_order         INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '同书目录排序值（升序）',
    created_at         DATETIME(3)     NOT NULL COMMENT '创建时间（UTC）',
    updated_at         DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_folder_id (folder_id),
    UNIQUE KEY uk_book_name (book_id, name),
    UNIQUE KEY uk_book_source_chapter (book_id, source_chapter_ref),
    KEY idx_user_book_sort (user_id, book_id, sort_order, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='书籍碎片目录表';

CREATE TABLE IF NOT EXISTS reading_note_headings (
    id         BIGINT UNSIGNED  NOT NULL AUTO_INCREMENT COMMENT '小节标题自增主键',
    heading_id VARCHAR(64)      NOT NULL COMMENT '小节标题业务唯一 ID（Snowflake）',
    folder_id  VARCHAR(64)      NOT NULL COMMENT '关联 reading_note_folders.folder_id',
    book_id    VARCHAR(64)      NOT NULL COMMENT '关联 reading_books.book_id',
    user_id    VARCHAR(64)      NOT NULL COMMENT '所属用户业务 ID（users.user_id）',
    level      TINYINT UNSIGNED NOT NULL COMMENT '标题层级：1 一级标题，2 二级标题',
    parent_id  VARCHAR(64)      NOT NULL DEFAULT '' COMMENT '父级一级标题 heading_id（一级标题为空串）',
    title      VARCHAR(128)     NOT NULL COMMENT '标题名称（业务限制 1~60 字符）',
    sort_order INT UNSIGNED     NOT NULL DEFAULT 0 COMMENT '同级标题排序值（升序）',
    created_at DATETIME(3)      NOT NULL COMMENT '创建时间（UTC）',
    updated_at DATETIME(3)      NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_heading_id (heading_id),
    KEY idx_folder_sort (folder_id, level, sort_order, id),
    KEY idx_book_id (book_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='碎片目录内一二级标题表';

CREATE TABLE IF NOT EXISTS reading_notes (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '碎片笔记自增主键',
    note_id       VARCHAR(64)     NOT NULL COMMENT '碎片笔记业务唯一 ID（Snowflake）',
    book_id       VARCHAR(64)     NOT NULL COMMENT '关联 reading_books.book_id',
    user_id       VARCHAR(64)     NOT NULL COMMENT '所属用户业务 ID（users.user_id）',
    folder_id     VARCHAR(64)     NOT NULL COMMENT '所属碎片目录 folder_id（必填）',
    heading_id    VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '所属小节 heading_id（空串表示章顶默认区）',
    concept_id    VARCHAR(64)     NOT NULL DEFAULT '' COMMENT '关联核心概念 concept_id（选填）',
    type          VARCHAR(24)     NOT NULL COMMENT '碎片类型：quote/story/association/question/insight/emotion/action',
    content       TEXT            NOT NULL COMMENT '碎片正文内容（业务限制 1~2000 字符）',
    source_quote  TEXT            NULL COMMENT '关联原文摘录（选填，业务限制 0~2000 字符）',
    location      VARCHAR(128)    NOT NULL DEFAULT '' COMMENT '页码或章节位置描述',
    source        VARCHAR(24)     NOT NULL DEFAULT 'manual' COMMENT '来源枚举：manual 手动、weread_sync 微信读书同步',
    source_ref_id VARCHAR(128)    NULL DEFAULT NULL COMMENT '外部来源唯一标识（如 bookmark:<id>/review:<id>，手动为 NULL）',
    source_url    VARCHAR(512)    NOT NULL DEFAULT '' COMMENT '外部原文跳转链接',
    starred       TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '是否星标精选（0 否，1 是）',
    answer        TEXT            NULL COMMENT '疑问解答内容（仅 question 类型使用）',
    resolved      TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '疑问是否已解（0 未解，1 已解）',
    done          TINYINT(1)      NOT NULL DEFAULT 0 COMMENT '行动灵感是否已践行（0 未完成，1 已完成）',
    emotion_mood  VARCHAR(16)     NOT NULL DEFAULT '' COMMENT '情绪标签（仅 emotion 类型：joy/anger/sadness/delight）',
    sort_order    INT UNSIGNED    NOT NULL DEFAULT 0 COMMENT '同分组内排序值（升序）',
    deleted_at    DATETIME(3)     NULL DEFAULT NULL COMMENT '软删除时间（UTC；NULL 为正常，用于同步去重防复活）',
    created_at    DATETIME(3)     NOT NULL COMMENT '创建时间（UTC）',
    updated_at    DATETIME(3)     NOT NULL COMMENT '最近更新时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_note_id (note_id),
    UNIQUE KEY uk_book_source_ref (book_id, source, source_ref_id),
    KEY idx_book_folder_deleted (book_id, folder_id, deleted_at, sort_order, id),
    KEY idx_user_book_type_deleted (user_id, book_id, deleted_at, type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='书籍碎片笔记主表';

CREATE TABLE IF NOT EXISTS reading_note_mindmap_links (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '关联自增主键',
    book_id    VARCHAR(64)     NOT NULL COMMENT '关联 reading_books.book_id',
    note_id    VARCHAR(64)     NOT NULL COMMENT '关联 reading_notes.note_id',
    node_id    VARCHAR(64)     NOT NULL COMMENT '思维导图节点 ID（mind-elixir node.id）',
    created_at DATETIME(3)     NOT NULL COMMENT '关联创建时间（UTC）',
    PRIMARY KEY (id),
    UNIQUE KEY uk_note_node (note_id, node_id),
    KEY idx_book_node (book_id, node_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='碎片笔记与思维导图节点关联表';
