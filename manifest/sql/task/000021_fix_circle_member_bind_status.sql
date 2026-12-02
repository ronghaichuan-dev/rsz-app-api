-- 修正历史数据中 bind_status 与 user_id 不一致的记录。
-- 绑定状态以 user_id 为准：user_id>0 表示已绑定账号，user_id=0 表示尚未绑定的成员档案。
-- 此前 createCircleMember 无条件写入 bind_status=1，导致未绑定成员被误标为已绑定。
UPDATE task_circle_member
SET bind_status = CASE WHEN user_id > 0 THEN 1 ELSE 0 END
WHERE bind_status <> CASE WHEN user_id > 0 THEN 1 ELSE 0 END;
