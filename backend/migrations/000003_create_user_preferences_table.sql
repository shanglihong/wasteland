-- 000003_create_user_preferences_table.sql
-- 新增用户个人偏好配置表：user_preferences（快捷入口与搜索引擎有序列表）。
-- 约束：
-- 1. 主键 id 统一使用自增 BIGINT UNSIGNED；通过 uk_user_id 保障单用户唯一记录。
-- 2. quick_links_json 与 search_engines_json 允许为 NULL，用于精确区分未自定义（NULL，客户端回退默认预设）与已自定义（快捷入口允许 [] 清空）。
-- 3. 不使用物理外键，由应用层与领域层保障数据一致性与合法性。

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
