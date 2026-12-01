-- 文件上传登记表：客户端直传对象存储后，把文件元数据登记到 task 服务。
-- 用途：任务完成照片凭证、奖励照片、头像等。后端不承载文件二进制流量。

CREATE TABLE IF NOT EXISTS task_upload_file (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '文件编号',
    uploader_user_id BIGINT UNSIGNED NOT NULL COMMENT '上传者账号编号',
    member_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联圈内成员编号，0表示不关联',
    usage_type VARCHAR(32) NOT NULL COMMENT '用途：avatar头像/task_photo任务照片/reward奖励照片',
    file_url VARCHAR(1024) NOT NULL COMMENT '对象存储文件地址',
    file_name VARCHAR(256) NOT NULL DEFAULT '' COMMENT '原始文件名',
    content_type VARCHAR(64) NOT NULL DEFAULT '' COMMENT '文件MIME类型',
    file_size BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '文件字节数',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '登记时间UTC',
    PRIMARY KEY (id),
    KEY idx_uploader (uploader_user_id),
    KEY idx_member (member_id),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='task 上传文件登记表';
