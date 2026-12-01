-- 圈子时区字段已无业务用途：任务截止时间统一用 deadline_at 秒级时间戳，前端按手机本地时区展示。
-- 删除 task_circle.timezone 列，与接口 DTO 中 timezone 字段的清理保持一致。
ALTER TABLE task_circle DROP COLUMN timezone;
