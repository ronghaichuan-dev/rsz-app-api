-- 绑定状态语义调整：由 0未绑定/1已绑定 改为 1已绑定/2未绑定。
-- 000021 已按 user_id 把历史数据修正为 0/1，这里将 0 平移为 2，1 保持不变。
UPDATE task_circle_member SET bind_status = 2 WHERE bind_status = 0;

-- 同步列默认值与注释，避免后续直接插入的记录落入已废弃的 0。
ALTER TABLE task_circle_member
    MODIFY COLUMN bind_status TINYINT NOT NULL DEFAULT 2 COMMENT '绑定状态：1已绑定/2未绑定';
