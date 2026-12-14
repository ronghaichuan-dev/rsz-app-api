-- 账号级每日提醒：开关、当地提醒时刻与 IANA 时区。
-- 服务端按用户时区在 daily_reminder_time 写入一条 notify_type=daily_reminder 的站内通知，
-- 客户端本机不再负责跨设备同步；同一用户同一当地日期只发送一次。
ALTER TABLE task_user_setting
    ADD COLUMN daily_reminder_enabled TINYINT NOT NULL DEFAULT 0 COMMENT '每日提醒开关：1开启/0关闭' AFTER notify_enabled,
    ADD COLUMN daily_reminder_time VARCHAR(5) NOT NULL DEFAULT '09:00' COMMENT '每日提醒时刻HH:mm，按daily_reminder_timezone解释' AFTER daily_reminder_enabled,
    ADD COLUMN daily_reminder_timezone VARCHAR(64) NOT NULL DEFAULT 'Asia/Shanghai' COMMENT '每日提醒时区IANA标识' AFTER daily_reminder_time;

-- 每日提醒发送去重表：唯一索引保证多副本部署每个当地日期只发送一次。
CREATE TABLE IF NOT EXISTS task_daily_reminder_delivery (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '发送记录编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    local_date DATE NOT NULL COMMENT '用户当地日期yyyy-MM-dd',
    created_at BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_local_date (user_id, local_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分每日提醒发送去重表';
