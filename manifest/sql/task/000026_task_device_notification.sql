-- 手机后台推送：设备令牌登记/更新/解绑，以及按通知事件生成的待发表。
-- 设备偏好与 kids 服务保持一致，但数据留在 task 独立库，避免跨库直连。
CREATE TABLE IF NOT EXISTS task_device_notification (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '设备编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    device_id VARCHAR(128) NOT NULL COMMENT '客户端设备编号',
    platform VARCHAR(16) NOT NULL DEFAULT '' COMMENT '平台：ios/android/web',
    device_token VARCHAR(512) NOT NULL DEFAULT '' COMMENT 'APNs设备令牌；空串表示已解绑或尚未授权',
    authorized TINYINT NOT NULL DEFAULT 0 COMMENT '是否已授权通知：1是/0否',
    task_enabled TINYINT NOT NULL DEFAULT 1 COMMENT '任务类提醒开关：1开/0关',
    reward_enabled TINYINT NOT NULL DEFAULT 1 COMMENT '奖励类提醒开关：1开/0关',
    member_enabled TINYINT NOT NULL DEFAULT 1 COMMENT '成员类提醒开关：1开/0关',
    created_at BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)',
    updated_at BIGINT NOT NULL DEFAULT 0 COMMENT 'updated_at unix秒(UTC)',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_device (user_id, device_id),
    KEY idx_device_token (device_token),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分设备推送令牌表';

-- 推送待发表：写站内通知时在同一事务内入队，派发器按状态重试。
-- payload 固定包含 notifyType、circleId、referenceId，referenceId 语义见接口文档。
CREATE TABLE IF NOT EXISTS task_push_delivery (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '推送记录编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '接收账号编号',
    device_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '设备编号',
    platform VARCHAR(16) NOT NULL DEFAULT '' COMMENT '平台：ios/android/web',
    device_token VARCHAR(512) NOT NULL DEFAULT '' COMMENT '入队时的设备令牌快照',
    notify_type VARCHAR(32) NOT NULL DEFAULT '' COMMENT '通知类型',
    circle_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联圈子编号',
    reference_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '关联业务编号',
    title VARCHAR(128) NOT NULL DEFAULT '' COMMENT '推送标题',
    content VARCHAR(512) NOT NULL DEFAULT '' COMMENT '推送正文',
    payload TEXT NULL COMMENT 'APNs自定义负载JSON',
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending待发/sent已发/failed失败/skipped跳过',
    attempts INT NOT NULL DEFAULT 0 COMMENT '派发尝试次数',
    last_error VARCHAR(512) NOT NULL DEFAULT '' COMMENT '最近一次失败原因',
    created_at BIGINT NOT NULL DEFAULT 0 COMMENT 'created_at unix秒(UTC)',
    sent_at BIGINT NOT NULL DEFAULT 0 COMMENT '发送成功时间unix秒(UTC)',
    PRIMARY KEY (id),
    KEY idx_status_created (status, created_at),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分推送待发表';
