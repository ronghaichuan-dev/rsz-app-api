-- 任务截止时间改为绝对秒级时间戳（前端按手机时区选好后传绝对时刻）。
-- 历史 time_limit=custom 的任务按 任务日期+HH:mm+圈子时区 换算出 deadline_at。
ALTER TABLE task_definition ADD COLUMN deadline_at BIGINT NOT NULL DEFAULT 0 COMMENT '任务截止时间点Unix秒(UTC)，0表示无截止' AFTER time_limit_time;

-- 历史数据回填由应用层按下述规则完成：deadline_at = (start_date + time_limit_time 按 circle.timezone 解释) 的 UTC 秒。
-- 因为需要 IANA 时区运算，SQL 侧无法可靠处理，已在服务启动迁移中完成或由运营脚本处理。

ALTER TABLE task_definition ADD INDEX idx_deadline_at (deadline_at);
