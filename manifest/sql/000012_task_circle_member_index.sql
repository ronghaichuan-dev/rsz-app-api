-- task 圈子成员表索引调整。
-- 未绑定成员的 user_id 为 0，允许同一圈子存在多个未绑定成员，唯一约束改为普通索引。

ALTER TABLE task_circle_member DROP INDEX uk_circle_user;
ALTER TABLE task_circle_member ADD KEY idx_circle_user (circle_id, user_id);
