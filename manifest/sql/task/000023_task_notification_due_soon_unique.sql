-- 多副本部署下，due-soon 提醒需要数据库层面的幂等约束。
-- 先清理历史重复通知，再对 due_soon 类型加唯一索引；其他通知类型不受影响。
-- 执行前请先备份 task_notification 表。
DELETE n1
FROM task_notification AS n1
JOIN task_notification AS n2
  ON n1.notify_type = n2.notify_type
 AND n1.reference_id = n2.reference_id
 AND n1.user_id = n2.user_id
 AND n1.id > n2.id
WHERE n1.notify_type = 'task_due_soon';

ALTER TABLE task_notification
    ADD COLUMN due_soon_dedupe VARCHAR(128)
        GENERATED ALWAYS AS (
            CASE WHEN notify_type = 'task_due_soon' THEN reference_id ELSE NULL END
        ) STORED;

ALTER TABLE task_notification
    ADD UNIQUE KEY uk_due_soon_dedupe (user_id, due_soon_dedupe);
