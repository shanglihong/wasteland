-- 000004_add_user_credentials_provider_index.sql
-- 为 user_credentials 表补充 (provider, id) 联合索引，支持按外部渠道（如 weread）有序全量扫描与联表查询。

ALTER TABLE user_credentials
    ADD KEY idx_provider_id (provider, id);
