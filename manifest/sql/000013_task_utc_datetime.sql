-- task 服务时间字段国际化改造。
-- 目标：数据库 DATETIME 统一以 UTC 存储，精度提升到毫秒，对外统一返回 Unix 毫秒时间戳。
-- 变更前，历史 DATETIME 写入的是服务器本地时区（Asia/Shanghai, UTC+8）的墙上时间，
-- 本迁移用 CONVERT_TZ 把这些值从 +08:00 归一化到 UTC，保证绝对时间点不变。
-- 注意：DATE 类型字段（due_date/start_date/end_date）是业务日历日期，无时区语义，保持不变。

-- ============================================================
-- 第一步：历史数据归一化。将 UTC+8 墙上时间转换为 UTC 墙上时间。
-- 只处理非空值；更新操作会触发 ON UPDATE CURRENT_TIMESTAMP 的列需单独处理。
-- ============================================================
UPDATE task_account SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_account SET deleted_at = CONVERT_TZ(deleted_at, '+08:00', '+00:00') WHERE deleted_at IS NOT NULL;
UPDATE task_account_binding SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_assignment SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_cancellation SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), cancelled_at = CONVERT_TZ(cancelled_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_circle SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_circle SET deleted_at = CONVERT_TZ(deleted_at, '+08:00', '+00:00') WHERE deleted_at IS NOT NULL;
UPDATE task_circle_member SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_circle_member SET deleted_at = CONVERT_TZ(deleted_at, '+08:00', '+00:00') WHERE deleted_at IS NOT NULL;
UPDATE task_circle_selection SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_completion SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), completed_at = CONVERT_TZ(completed_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_definition SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_definition SET deleted_at = CONVERT_TZ(deleted_at, '+08:00', '+00:00') WHERE deleted_at IS NOT NULL;
UPDATE task_identity_session SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), issued_at = CONVERT_TZ(issued_at, '+08:00', '+00:00'), expires_at = CONVERT_TZ(expires_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_identity_session SET revoked_at = CONVERT_TZ(revoked_at, '+08:00', '+00:00') WHERE revoked_at IS NOT NULL;
UPDATE task_invitation SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00'), expires_at = CONVERT_TZ(expires_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_invitation SET used_at = CONVERT_TZ(used_at, '+08:00', '+00:00') WHERE used_at IS NOT NULL;
UPDATE task_notification SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_occurrence SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_request_deduplication SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_reward_assignment SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_reward_definition SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_reward_definition SET deleted_at = CONVERT_TZ(deleted_at, '+08:00', '+00:00') WHERE deleted_at IS NOT NULL;
UPDATE task_reward_exchange SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00'), exchanged_at = CONVERT_TZ(exchanged_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_reward_exchange SET handled_at = CONVERT_TZ(handled_at, '+08:00', '+00:00') WHERE handled_at IS NOT NULL;
UPDATE task_star_balance SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_star_ledger SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_tag SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;
UPDATE task_tag SET deleted_at = CONVERT_TZ(deleted_at, '+08:00', '+00:00') WHERE deleted_at IS NOT NULL;
UPDATE task_user_setting SET created_at = CONVERT_TZ(created_at, '+08:00', '+00:00'), updated_at = CONVERT_TZ(updated_at, '+08:00', '+00:00') WHERE created_at IS NOT NULL;

-- ============================================================
-- 第二步：精度提升到毫秒，默认值改为 UTC_TIMESTAMP(3)。
-- ============================================================
ALTER TABLE task_account MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY deleted_at DATETIME(3) NULL DEFAULT NULL COMMENT '删除时间(UTC)';
ALTER TABLE task_account_binding MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)';
ALTER TABLE task_assignment MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)';
ALTER TABLE task_cancellation MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY cancelled_at DATETIME(3) NOT NULL COMMENT '取消时间(UTC)';
ALTER TABLE task_circle MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY deleted_at DATETIME(3) NULL DEFAULT NULL COMMENT '删除时间(UTC)';
ALTER TABLE task_circle_member MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY deleted_at DATETIME(3) NULL DEFAULT NULL COMMENT '删除时间(UTC)';
ALTER TABLE task_circle_selection MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)';
ALTER TABLE task_completion MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY completed_at DATETIME(3) NOT NULL COMMENT '完成时间(UTC)';
ALTER TABLE task_definition MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY deleted_at DATETIME(3) NULL DEFAULT NULL COMMENT '删除时间(UTC)';
ALTER TABLE task_identity_session MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY issued_at DATETIME(3) NOT NULL COMMENT '签发时间(UTC)', MODIFY expires_at DATETIME(3) NOT NULL COMMENT '过期时间(UTC)', MODIFY revoked_at DATETIME(3) NULL DEFAULT NULL COMMENT '撤销时间(UTC)';
ALTER TABLE task_invitation MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY expires_at DATETIME(3) NOT NULL COMMENT '过期时间(UTC)', MODIFY used_at DATETIME(3) NULL DEFAULT NULL COMMENT '使用时间(UTC)';
ALTER TABLE task_notification MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)';
ALTER TABLE task_occurrence MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)';
ALTER TABLE task_request_deduplication MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)';
ALTER TABLE task_reward_assignment MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)';
ALTER TABLE task_reward_definition MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY deleted_at DATETIME(3) NULL DEFAULT NULL COMMENT '删除时间(UTC)';
ALTER TABLE task_reward_exchange MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY exchanged_at DATETIME(3) NOT NULL COMMENT '兑换时间(UTC)', MODIFY handled_at DATETIME(3) NULL DEFAULT NULL COMMENT '兑现处理时间(UTC)';
ALTER TABLE task_star_balance MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)';
ALTER TABLE task_star_ledger MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)';
ALTER TABLE task_tag MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)', MODIFY deleted_at DATETIME(3) NULL DEFAULT NULL COMMENT '删除时间(UTC)';
ALTER TABLE task_user_setting MODIFY created_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '创建时间(UTC)', MODIFY updated_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3)) COMMENT '更新时间(UTC)';
