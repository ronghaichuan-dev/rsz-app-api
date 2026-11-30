-- 修复并发游客登录创建重复账号的问题。
-- 游客账号(account_type='guest')要求同一 device_id 只有一条记录；
-- OAuth 账号允许同设备多账号，表达式对非游客返回 NULL（MySQL 唯一索引允许多个 NULL）。

-- 1. 清理历史重复游客账号：同一 device_id 保留 id 最小的一条。
-- 先把重复账号的会话迁移到保留账号（token_hash 唯一冲突则忽略）。
INSERT IGNORE INTO task_identity_session (user_id, token_hash, device_id, issued_at, expires_at, revoked_at, created_at)
SELECT k.min_id, s.token_hash, s.device_id, s.issued_at, s.expires_at, s.revoked_at, s.created_at
FROM task_identity_session s
JOIN task_account a ON a.id = s.user_id
JOIN (
  SELECT device_id, MIN(id) AS min_id
  FROM task_account
  WHERE account_type='guest' AND device_id IS NOT NULL
  GROUP BY device_id HAVING COUNT(*)>1
) k ON k.device_id = a.device_id
WHERE a.account_type='guest' AND a.id > k.min_id;

-- 删除这些重复账号的会话
DELETE s FROM task_identity_session s
JOIN task_account a ON a.id = s.user_id
JOIN (
  SELECT device_id, MIN(id) AS min_id
  FROM task_account
  WHERE account_type='guest' AND device_id IS NOT NULL
  GROUP BY device_id HAVING COUNT(*)>1
) k ON k.device_id = a.device_id
WHERE a.account_type='guest' AND a.id > k.min_id;

-- 成员关系：重复账号的成员先迁移到保留账号（忽略已存在的 circle+user 冲突），再删除。
INSERT IGNORE INTO task_circle_member (circle_id, user_id, role, display_name, avatar_url, avatar_style, bind_status, status, created_at)
SELECT m.circle_id, k.min_id, m.role, m.display_name, m.avatar_url, m.avatar_style, m.bind_status, m.status, m.created_at
FROM task_circle_member m
JOIN task_account a ON a.id = m.user_id
JOIN (
  SELECT device_id, MIN(id) AS min_id
  FROM task_account
  WHERE account_type='guest' AND device_id IS NOT NULL
  GROUP BY device_id HAVING COUNT(*)>1
) k ON k.device_id = a.device_id
WHERE a.account_type='guest' AND a.id > k.min_id;

DELETE m FROM task_circle_member m
JOIN task_account a ON a.id = m.user_id
JOIN (
  SELECT device_id, MIN(id) AS min_id
  FROM task_account
  WHERE account_type='guest' AND device_id IS NOT NULL
  GROUP BY device_id HAVING COUNT(*)>1
) k ON k.device_id = a.device_id
WHERE a.account_type='guest' AND a.id > k.min_id;

-- 删除重复游客账号本体
DELETE a FROM task_account a
JOIN (
  SELECT device_id, MIN(id) AS min_id
  FROM task_account
  WHERE account_type='guest' AND device_id IS NOT NULL
  GROUP BY device_id HAVING COUNT(*)>1
) k ON k.device_id = a.device_id
WHERE a.account_type='guest' AND a.id > k.min_id;

-- 2. 添加条件唯一索引：仅游客账号的 device_id 参与唯一性约束。
ALTER TABLE task_account ADD UNIQUE KEY uk_guest_device ((CASE WHEN account_type='guest' THEN device_id ELSE NULL END));
