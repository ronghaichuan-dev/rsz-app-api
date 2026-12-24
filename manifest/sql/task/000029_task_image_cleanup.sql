-- 仅服务端确认或经人工核验的上传登记具备存储定位信息，历史 URL 不自动取得删除权限。
ALTER TABLE task_upload_file
    ADD COLUMN storage_provider VARCHAR(16) NOT NULL DEFAULT '' COMMENT '受管存储方式：oss对象存储/local本地目录，空表示未核验',
    ADD COLUMN storage_location VARCHAR(1024) NOT NULL DEFAULT '' COMMENT '存储位置：对象存储桶及区域或本地绝对目录',
    ADD COLUMN object_key VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin DEFAULT NULL COMMENT '服务端确认的对象键，未核验时为空',
    ADD COLUMN cleanup_status TINYINT UNSIGNED NOT NULL DEFAULT 1 COMMENT '清理状态：1可用/2待清理/3清理中/4已清理/5上传中',
    ADD COLUMN cleanup_after BIGINT NOT NULL DEFAULT 0 COMMENT '下次可领取的时间或领取到期时间，Unix秒，0表示未安排',
    ADD COLUMN cleanup_attempts INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '连续清理失败次数',
    ADD COLUMN cleanup_refresh_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '清理时提交的内容分发缓存刷新任务编号',
    ADD UNIQUE KEY uk_object_key (object_key),
    ADD KEY idx_cleanup_due (cleanup_after, id),
    ADD KEY idx_uploader_cleanup (uploader_user_id, cleanup_status, usage_type),
    ADD KEY idx_file_url (file_url(255));

-- 按对象链接或文件编号查找现有引用，避免为每张待清理图片扫描业务表。
ALTER TABLE task_account ADD KEY idx_avatar_url (avatar_url(255));
ALTER TABLE task_circle ADD KEY idx_avatar_url (avatar_url(255));
ALTER TABLE task_circle_member ADD KEY idx_avatar_url (avatar_url(255));
ALTER TABLE task_completion ADD KEY idx_photo_asset_id (photo_asset_id);
ALTER TABLE task_reward_definition ADD KEY idx_photo_asset_id (photo_asset_id);
