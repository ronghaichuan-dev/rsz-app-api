-- 为同一所有者下的圈子名称查重建立联合索引。
ALTER TABLE task_circle
    ADD KEY idx_owner_name_status_deleted (owner_user_id, name, status, deleted_at);
