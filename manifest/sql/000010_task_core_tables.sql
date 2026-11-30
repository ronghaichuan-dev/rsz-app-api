-- 任务积分微服务核心表结构。
-- 本文件属于 rslytics_task 独立数据库，与 kids 服务完全隔离。
-- 表名统一使用 task_ 前缀，字段与表注释统一使用中文。

-- 账号表：保存游客、Google、Apple 及邀请码用户的基础身份。
CREATE TABLE IF NOT EXISTS task_account (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '账号编号',
    audit_id VARCHAR(64) NOT NULL DEFAULT '' COMMENT '对外展示的账号标识',
    account_type VARCHAR(20) NOT NULL DEFAULT 'guest' COMMENT '账号类型：guest游客/google谷歌/apple苹果/invite邀请码',
    display_name VARCHAR(64) NOT NULL DEFAULT '' COMMENT '展示昵称',
    avatar_url VARCHAR(512) NOT NULL DEFAULT '' COMMENT '头像地址',
    avatar_style VARCHAR(64) NOT NULL DEFAULT '' COMMENT '虚拟形象样式',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1正常/0禁用',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at DATETIME NULL DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_audit_id (audit_id),
    KEY idx_account_type (account_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分账号表';

-- 授权身份绑定表：保存 provider 与 sub 的唯一绑定关系。
CREATE TABLE IF NOT EXISTS task_account_binding (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '绑定编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    provider VARCHAR(20) NOT NULL COMMENT '授权提供方：google/apple',
    provider_sub VARCHAR(128) NOT NULL COMMENT '授权方唯一用户标识',
    device_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '绑定设备编号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_provider_sub (provider, provider_sub),
    KEY idx_user_id (user_id),
    KEY idx_device_id (device_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分授权绑定表';

-- 登录会话表：保存 JWT 访问令牌及其有效性。
CREATE TABLE IF NOT EXISTS task_identity_session (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '会话编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    token_hash VARCHAR(128) NOT NULL COMMENT '访问令牌哈希',
    device_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '设备编号',
    issued_at DATETIME NOT NULL COMMENT '签发时间',
    expires_at DATETIME NOT NULL COMMENT '过期时间',
    revoked_at DATETIME NULL DEFAULT NULL COMMENT '撤销时间',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_token_hash (token_hash),
    KEY idx_user_id (user_id),
    KEY idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分登录会话表';

-- 圈子表：保存群组/家庭圈子基础信息。
CREATE TABLE IF NOT EXISTS task_circle (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '圈子编号',
    owner_user_id BIGINT UNSIGNED NOT NULL COMMENT '创建者账号编号',
    name VARCHAR(64) NOT NULL COMMENT '圈子名称',
    avatar_url VARCHAR(512) NOT NULL DEFAULT '' COMMENT '圈子头像地址',
    description VARCHAR(256) NOT NULL DEFAULT '' COMMENT '圈子描述',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1正常/0解散',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at DATETIME NULL DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (id),
    KEY idx_owner_user_id (owner_user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分圈子表';

-- 圈子成员表：保存账号在圈子中的角色和绑定状态。
CREATE TABLE IF NOT EXISTS task_circle_member (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '成员编号',
    circle_id BIGINT UNSIGNED NOT NULL COMMENT '圈子编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    role VARCHAR(20) NOT NULL COMMENT '角色：owner所有者/administrator管理员/member成员',
    display_name VARCHAR(64) NOT NULL DEFAULT '' COMMENT '圈内展示名称',
    avatar_url VARCHAR(512) NOT NULL DEFAULT '' COMMENT '圈内头像地址',
    avatar_style VARCHAR(64) NOT NULL DEFAULT '' COMMENT '虚拟形象样式',
    bind_status TINYINT NOT NULL DEFAULT 0 COMMENT '绑定状态：0未绑定/1已绑定',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1正常/0移除',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at DATETIME NULL DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_circle_user (circle_id, user_id),
    KEY idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分圈子成员表';

-- 圈子选择表：保存用户当前选中的圈子。
CREATE TABLE IF NOT EXISTS task_circle_selection (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '选择编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    circle_id BIGINT UNSIGNED NOT NULL COMMENT '圈子编号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分圈子选择表';

-- 邀请码表：保存管理员和成员邀请码及其使用状态。
CREATE TABLE IF NOT EXISTS task_invitation (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '邀请编号',
    circle_id BIGINT UNSIGNED NOT NULL COMMENT '圈子编号',
    inviter_user_id BIGINT UNSIGNED NOT NULL COMMENT '邀请人账号编号',
    invite_code VARCHAR(16) NOT NULL COMMENT '邀请码',
    invite_role VARCHAR(20) NOT NULL COMMENT '邀请角色：administrator管理员/member成员',
    bind_member_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '绑定的成员编号，0表示不限定',
    expires_at DATETIME NOT NULL COMMENT '过期时间',
    used_by BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '使用人账号编号',
    used_at DATETIME NULL DEFAULT NULL COMMENT '使用时间',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1有效/0已使用或失效',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_invite_code (invite_code),
    KEY idx_circle_id (circle_id),
    KEY idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分邀请码表';

-- 任务标签表：保存圈子下的任务标签。
CREATE TABLE IF NOT EXISTS task_tag (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '标签编号',
    circle_id BIGINT UNSIGNED NOT NULL COMMENT '圈子编号',
    name VARCHAR(64) NOT NULL COMMENT '标签名称',
    icon VARCHAR(128) NOT NULL DEFAULT '' COMMENT '标签图标',
    color VARCHAR(32) NOT NULL DEFAULT '' COMMENT '标签颜色',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1正常/0删除',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at DATETIME NULL DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (id),
    KEY idx_circle_id (circle_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分任务标签表';

-- 任务定义表：保存任务的静态配置、重复规则和提醒设置。
CREATE TABLE IF NOT EXISTS task_definition (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '任务编号',
    circle_id BIGINT UNSIGNED NOT NULL COMMENT '圈子编号',
    creator_user_id BIGINT UNSIGNED NOT NULL COMMENT '创建人账号编号',
    title VARCHAR(128) NOT NULL COMMENT '任务名称',
    notes VARCHAR(512) NOT NULL DEFAULT '' COMMENT '任务备注',
    icon VARCHAR(128) NOT NULL DEFAULT '' COMMENT '任务图标',
    tag_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '任务标签编号',
    reward_stars INT NOT NULL DEFAULT 0 COMMENT '每次完成奖励星星数',
    penalty_stars INT NOT NULL DEFAULT 0 COMMENT '未完成惩罚星星数',
    repeat_rule VARCHAR(32) NOT NULL DEFAULT 'none' COMMENT '重复规则：none/day/week/month/year/custom',
    repeat_config VARCHAR(512) NOT NULL DEFAULT '' COMMENT '重复规则配置，JSON格式',
    time_limit VARCHAR(32) NOT NULL DEFAULT 'all_day' COMMENT '时间限制：all_day限时按custom配置',
    reminder_config VARCHAR(512) NOT NULL DEFAULT '' COMMENT '提醒配置，JSON格式',
    start_date DATE NULL DEFAULT NULL COMMENT '开始日期',
    end_date DATE NULL DEFAULT NULL COMMENT '结束日期',
    require_photo TINYINT NOT NULL DEFAULT 0 COMMENT '是否需要照片凭证：1需要/0不需要',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1正常/0删除',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at DATETIME NULL DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (id),
    KEY idx_circle_id (circle_id),
    KEY idx_creator_user_id (creator_user_id),
    KEY idx_tag_id (tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分任务定义表';

-- 任务分配表：保存任务与成员的多对多分配关系。
CREATE TABLE IF NOT EXISTS task_assignment (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '分配编号',
    task_id BIGINT UNSIGNED NOT NULL COMMENT '任务编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_task_member (task_id, member_id),
    KEY idx_member_id (member_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分任务分配表';

-- 任务实例表：保存按日期展开的任务occurrences。
CREATE TABLE IF NOT EXISTS task_occurrence (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '任务实例编号',
    task_id BIGINT UNSIGNED NOT NULL COMMENT '任务编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    due_date DATE NOT NULL COMMENT '任务所属日期',
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending待完成/completed已完成/cancelled已取消',
    version INT NOT NULL DEFAULT 1 COMMENT '乐观锁版本号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_task_member_date (task_id, member_id, due_date),
    KEY idx_member_date (member_id, due_date),
    KEY idx_due_date (due_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分任务实例表';

-- 任务完成表：保存任务完成记录及照片凭证。
CREATE TABLE IF NOT EXISTS task_completion (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '完成编号',
    occurrence_id BIGINT UNSIGNED NOT NULL COMMENT '任务实例编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    photo_asset_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '照片凭证资源编号',
    note VARCHAR(256) NOT NULL DEFAULT '' COMMENT '完成说明',
    completed_at DATETIME NOT NULL COMMENT '完成时间',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_occurrence_id (occurrence_id),
    KEY idx_member_id (member_id),
    KEY idx_completed_at (completed_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分任务完成表';

-- 任务取消表：保存任务完成撤销记录。
CREATE TABLE IF NOT EXISTS task_cancellation (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '取消编号',
    occurrence_id BIGINT UNSIGNED NOT NULL COMMENT '任务实例编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    reason VARCHAR(256) NOT NULL DEFAULT '' COMMENT '取消原因',
    cancelled_at DATETIME NOT NULL COMMENT '取消时间',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_occurrence_id (occurrence_id),
    KEY idx_member_id (member_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分任务取消表';

-- 星星余额表：保存成员当前星星余额。
CREATE TABLE IF NOT EXISTS task_star_balance (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '余额编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    balance INT NOT NULL DEFAULT 0 COMMENT '当前星星余额',
    version INT NOT NULL DEFAULT 1 COMMENT '乐观锁版本号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_member_id (member_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分星星余额表';

-- 星星流水表：保存星星增减的追加式账本记录。
CREATE TABLE IF NOT EXISTS task_star_ledger (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '流水编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    change_type VARCHAR(32) NOT NULL COMMENT '变动类型：task_completion/task_cancel/reward_exchange/adjustment',
    amount INT NOT NULL COMMENT '变动数量，增加为正减少为负',
    balance_after INT NOT NULL COMMENT '变动后余额',
    title VARCHAR(128) NOT NULL DEFAULT '' COMMENT '流水标题',
    reference_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '关联业务编号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_member_id (member_id),
    KEY idx_member_created (member_id, created_at),
    KEY idx_change_type (change_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分星星流水表';

-- 奖励定义表：保存奖励配置。
CREATE TABLE IF NOT EXISTS task_reward_definition (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '奖励编号',
    circle_id BIGINT UNSIGNED NOT NULL COMMENT '圈子编号',
    creator_user_id BIGINT UNSIGNED NOT NULL COMMENT '创建人账号编号',
    name VARCHAR(128) NOT NULL COMMENT '奖励名称',
    icon VARCHAR(128) NOT NULL DEFAULT '' COMMENT '奖励图标',
    photo_asset_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '奖励照片资源编号',
    cost_stars INT NOT NULL DEFAULT 0 COMMENT '兑换所需星星数',
    repeat_rule VARCHAR(32) NOT NULL DEFAULT 'none' COMMENT '重复兑换规则：none/day/week/month',
    cooldown_days INT NOT NULL DEFAULT 0 COMMENT '兑换冷却天数',
    status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1正常/0删除',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    deleted_at DATETIME NULL DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (id),
    KEY idx_circle_id (circle_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分奖励定义表';

-- 奖励分配表：保存奖励与成员的多对多分配关系。
CREATE TABLE IF NOT EXISTS task_reward_assignment (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '分配编号',
    reward_id BIGINT UNSIGNED NOT NULL COMMENT '奖励编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_reward_member (reward_id, member_id),
    KEY idx_member_id (member_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分奖励分配表';

-- 奖励兑换表：保存兑换记录及兑现状态。
CREATE TABLE IF NOT EXISTS task_reward_exchange (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '兑换编号',
    reward_id BIGINT UNSIGNED NOT NULL COMMENT '奖励编号',
    member_id BIGINT UNSIGNED NOT NULL COMMENT '成员编号',
    cost_stars INT NOT NULL COMMENT '兑换耗费星星数',
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending待兑现/redeemed已兑现/cancelled已撤销',
    note VARCHAR(256) NOT NULL DEFAULT '' COMMENT '兑换备注',
    exchanged_at DATETIME NOT NULL COMMENT '兑换时间',
    handled_at DATETIME NULL DEFAULT NULL COMMENT '兑现处理时间',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    KEY idx_member_id (member_id),
    KEY idx_reward_id (reward_id),
    KEY idx_status (status),
    KEY idx_exchanged_at (exchanged_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分奖励兑换表';

-- 通知表：保存系统通知与兑换提醒。
CREATE TABLE IF NOT EXISTS task_notification (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '通知编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '接收人账号编号',
    circle_id BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '关联圈子编号',
    title VARCHAR(128) NOT NULL COMMENT '通知标题',
    content VARCHAR(512) NOT NULL DEFAULT '' COMMENT '通知内容',
    notify_type VARCHAR(32) NOT NULL DEFAULT 'system' COMMENT '通知类型：system系统/reward_exchange兑换提醒',
    read_status TINYINT NOT NULL DEFAULT 0 COMMENT '是否已读：1已读/0未读',
    reference_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '关联业务编号',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    KEY idx_user_read (user_id, read_status),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分通知表';

-- 用户设置表：保存主题、语言、每周起始日等偏好。
CREATE TABLE IF NOT EXISTS task_user_setting (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '设置编号',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    theme VARCHAR(20) NOT NULL DEFAULT 'light' COMMENT '主题：light浅色/dark深色/system跟随系统',
    language VARCHAR(20) NOT NULL DEFAULT 'zh-CN' COMMENT '语言标识',
    week_start VARCHAR(10) NOT NULL DEFAULT 'monday' COMMENT '每周起始日：monday周一/sunday周日',
    notify_enabled TINYINT NOT NULL DEFAULT 1 COMMENT '通知开关：1开启/0关闭',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分用户设置表';

-- 请求去重表：保存写操作幂等键，防止重复提交。
CREATE TABLE IF NOT EXISTS task_request_deduplication (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '去重编号',
    idempotency_key VARCHAR(128) NOT NULL COMMENT '幂等键',
    user_id BIGINT UNSIGNED NOT NULL COMMENT '账号编号',
    operation VARCHAR(64) NOT NULL COMMENT '操作标识',
    response_snapshot TEXT NULL COMMENT '响应快照，JSON格式',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (id),
    UNIQUE KEY uk_user_operation_key (user_id, operation, idempotency_key),
    KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务积分请求去重表';
