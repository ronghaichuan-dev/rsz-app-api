-- 全量时间点字段 DATETIME(3) -> BIGINT Unix秒(UTC)。
-- 日历日期与 time_limit_time 保持原样。毫秒精度丢弃（需求为秒级）。
-- 步骤：先 MODIFY 类型（DATETIME 隐式变成 YYYYMMDDHHMMSS 数字），再用 STR_TO_DATE 转成 Unix 秒。

-- 预处理：deleted_at 由可空 DATETIME 转为 NOT NULL BIGINT，先把 NULL 归一为 0。
UPDATE task_account SET deleted_at=0 WHERE deleted_at IS NULL;
UPDATE task_circle SET deleted_at=0 WHERE deleted_at IS NULL;
UPDATE task_circle_member SET deleted_at=0 WHERE deleted_at IS NULL;
UPDATE task_definition SET deleted_at=0 WHERE deleted_at IS NULL;
UPDATE task_reward_definition SET deleted_at=0 WHERE deleted_at IS NULL;
UPDATE task_tag SET deleted_at=0 WHERE deleted_at IS NULL;

-- task_account
ALTER TABLE task_account MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_account MODIFY COLUMN `deleted_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'deleted_at unix秒(UTC)，0未删除';
ALTER TABLE task_account MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_account SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`deleted_at`=IF(`deleted_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`deleted_at` AS CHAR),14),'%Y%m%d%H%i%s')), `deleted_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_account_binding
ALTER TABLE task_account_binding MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_account_binding MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_account_binding SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_assignment
ALTER TABLE task_assignment MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_assignment SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_cancellation
ALTER TABLE task_cancellation MODIFY COLUMN `cancelled_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'cancelled_at unix秒(UTC)';
ALTER TABLE task_cancellation MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_cancellation SET `cancelled_at`=IF(`cancelled_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`cancelled_at` AS CHAR),14),'%Y%m%d%H%i%s')), `cancelled_at`),`created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_circle
ALTER TABLE task_circle MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_circle MODIFY COLUMN `deleted_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'deleted_at unix秒(UTC)，0未删除';
ALTER TABLE task_circle MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_circle SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`deleted_at`=IF(`deleted_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`deleted_at` AS CHAR),14),'%Y%m%d%H%i%s')), `deleted_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_circle_member
ALTER TABLE task_circle_member MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_circle_member MODIFY COLUMN `deleted_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'deleted_at unix秒(UTC)，0未删除';
ALTER TABLE task_circle_member MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_circle_member SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`deleted_at`=IF(`deleted_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`deleted_at` AS CHAR),14),'%Y%m%d%H%i%s')), `deleted_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_circle_selection
ALTER TABLE task_circle_selection MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_circle_selection MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_circle_selection SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_completion
ALTER TABLE task_completion MODIFY COLUMN `completed_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'completed_at unix秒(UTC)';
ALTER TABLE task_completion MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_completion SET `completed_at`=IF(`completed_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`completed_at` AS CHAR),14),'%Y%m%d%H%i%s')), `completed_at`),`created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_definition
ALTER TABLE task_definition MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_definition MODIFY COLUMN `deleted_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'deleted_at unix秒(UTC)，0未删除';
ALTER TABLE task_definition MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_definition SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`deleted_at`=IF(`deleted_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`deleted_at` AS CHAR),14),'%Y%m%d%H%i%s')), `deleted_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_identity_session
ALTER TABLE task_identity_session MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_identity_session MODIFY COLUMN `expires_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'expires_at unix秒(UTC)';
ALTER TABLE task_identity_session MODIFY COLUMN `issued_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'issued_at unix秒(UTC)';
ALTER TABLE task_identity_session MODIFY COLUMN `revoked_at` BIGINT NULL DEFAULT NULL COMMENT 'revoked_at unix秒(UTC)';
UPDATE task_identity_session SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`expires_at`=IF(`expires_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`expires_at` AS CHAR),14),'%Y%m%d%H%i%s')), `expires_at`),`issued_at`=IF(`issued_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`issued_at` AS CHAR),14),'%Y%m%d%H%i%s')), `issued_at`),`revoked_at`=IF(`revoked_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`revoked_at` AS CHAR),14),'%Y%m%d%H%i%s')), `revoked_at`);

-- task_invitation
ALTER TABLE task_invitation MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_invitation MODIFY COLUMN `expires_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'expires_at unix秒(UTC)';
ALTER TABLE task_invitation MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
ALTER TABLE task_invitation MODIFY COLUMN `used_at` BIGINT NULL DEFAULT NULL COMMENT 'used_at unix秒(UTC)';
UPDATE task_invitation SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`expires_at`=IF(`expires_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`expires_at` AS CHAR),14),'%Y%m%d%H%i%s')), `expires_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`),`used_at`=IF(`used_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`used_at` AS CHAR),14),'%Y%m%d%H%i%s')), `used_at`);

-- task_notification
ALTER TABLE task_notification MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_notification SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_occurrence
ALTER TABLE task_occurrence MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_occurrence MODIFY COLUMN `penalty_applied_at` BIGINT NULL DEFAULT NULL COMMENT 'penalty_applied_at unix秒(UTC)';
ALTER TABLE task_occurrence MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_occurrence SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`penalty_applied_at`=IF(`penalty_applied_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`penalty_applied_at` AS CHAR),14),'%Y%m%d%H%i%s')), `penalty_applied_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_request_deduplication
ALTER TABLE task_request_deduplication MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_request_deduplication SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_reward_assignment
ALTER TABLE task_reward_assignment MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_reward_assignment SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_reward_definition
ALTER TABLE task_reward_definition MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_reward_definition MODIFY COLUMN `deleted_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'deleted_at unix秒(UTC)，0未删除';
ALTER TABLE task_reward_definition MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_reward_definition SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`deleted_at`=IF(`deleted_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`deleted_at` AS CHAR),14),'%Y%m%d%H%i%s')), `deleted_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_reward_exchange
ALTER TABLE task_reward_exchange MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_reward_exchange MODIFY COLUMN `exchanged_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'exchanged_at unix秒(UTC)';
ALTER TABLE task_reward_exchange MODIFY COLUMN `handled_at` BIGINT NULL DEFAULT NULL COMMENT 'handled_at unix秒(UTC)';
ALTER TABLE task_reward_exchange MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_reward_exchange SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`exchanged_at`=IF(`exchanged_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`exchanged_at` AS CHAR),14),'%Y%m%d%H%i%s')), `exchanged_at`),`handled_at`=IF(`handled_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`handled_at` AS CHAR),14),'%Y%m%d%H%i%s')), `handled_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_star_balance
ALTER TABLE task_star_balance MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_star_balance MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_star_balance SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_star_ledger
ALTER TABLE task_star_ledger MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_star_ledger SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_tag
ALTER TABLE task_tag MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_tag MODIFY COLUMN `deleted_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'deleted_at unix秒(UTC)，0未删除';
ALTER TABLE task_tag MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_tag SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`deleted_at`=IF(`deleted_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`deleted_at` AS CHAR),14),'%Y%m%d%H%i%s')), `deleted_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);

-- task_upload_file
ALTER TABLE task_upload_file MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
UPDATE task_upload_file SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`);

-- task_user_setting
ALTER TABLE task_user_setting MODIFY COLUMN `created_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)';
ALTER TABLE task_user_setting MODIFY COLUMN `updated_at` BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)';
UPDATE task_user_setting SET `created_at`=IF(`created_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`created_at` AS CHAR),14),'%Y%m%d%H%i%s')), `created_at`),`updated_at`=IF(`updated_at`>0, UNIX_TIMESTAMP(STR_TO_DATE(LEFT(CAST(`updated_at` AS CHAR),14),'%Y%m%d%H%i%s')), `updated_at`);
