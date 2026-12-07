-- 任务提醒：提醒时间按任务实例存储，重复任务每个实例各有自己的提醒时刻。
ALTER TABLE task_occurrence ADD COLUMN remind_at BIGINT NOT NULL DEFAULT 0 COMMENT '提醒绝对时间Unix秒，0表示不提醒' AFTER due_date;
ALTER TABLE task_occurrence ADD COLUMN remind_sent TINYINT NOT NULL DEFAULT 0 COMMENT '提醒是否已通知成员：0未通知/1已通知' AFTER remind_at;
ALTER TABLE task_occurrence ADD INDEX idx_remind_scan (remind_sent, remind_at);
