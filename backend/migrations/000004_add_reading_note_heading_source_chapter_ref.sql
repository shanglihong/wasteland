-- 000004_add_reading_note_heading_source_chapter_ref.sql
-- 为碎片目录小节标题表补充外部导入源章节唯一标识，用于微信读书二级章节自动归类与重命名后精准落位。

ALTER TABLE reading_note_headings
    ADD COLUMN source_chapter_ref VARCHAR(128) NULL DEFAULT NULL COMMENT '外部导入源二级章节唯一标识（如 weread:<chapterUid>，手动小节为 NULL）' AFTER title,
    ADD UNIQUE KEY uk_folder_source_chapter (folder_id, source_chapter_ref);
