-- 限时任务惩罚闭环：圈子时区 + 任务截止时间点 + 惩罚已扣标记。
-- 时间限制 time_limit=custom 时，time_limit_time(HH:mm) 表示任务所属日期的截止时刻，
-- 按圈子 timezone（IANA 时区标识）解释；超时未完成由后台 cron 扣 penalty_stars 并写流水。

-- 1. 圈子时区（缺省 UTC，创建时可由客户端传入）
ALTER TABLE task_circle ADD COLUMN timezone VARCHAR(64) NOT NULL DEFAULT 'UTC' COMMENT '圈子时区IANA标识，如Asia/Shanghai' AFTER name;

-- 2. 任务截止时间点（HH:mm，配合 time_limit=custom 使用）
ALTER TABLE task_definition ADD COLUMN time_limit_time VARCHAR(5) NOT NULL DEFAULT '' COMMENT '截止时间点HH:mm，仅time_limit=custom时有效' AFTER time_limit;

-- 3. 任务实例的惩罚已扣标记（0未扣/1已扣），用于 cron 幂等
ALTER TABLE task_occurrence ADD COLUMN penalty_applied TINYINT NOT NULL DEFAULT 0 COMMENT '惩罚是否已扣：0未扣/1已扣' AFTER status;
ALTER TABLE task_occurrence ADD COLUMN penalty_applied_at DATETIME(3) NULL DEFAULT NULL COMMENT '惩罚扣除时间UTC' AFTER penalty_applied;
ALTER TABLE task_occurrence ADD INDEX idx_penalty_pending (status, penalty_applied, due_date);
