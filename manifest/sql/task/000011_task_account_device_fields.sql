-- task 账号表补充设备与邮箱字段。
-- 游客登录需要按设备复用账号，授权登录需要保存服务端校验后的邮箱。

ALTER TABLE task_account
    ADD COLUMN device_id VARCHAR(128) NOT NULL DEFAULT '' COMMENT '登录设备编号，游客按此复用账号' AFTER avatar_style,
    ADD COLUMN email VARCHAR(128) NOT NULL DEFAULT '' COMMENT '授权登录校验后的邮箱' AFTER device_id;

ALTER TABLE task_account
    ADD KEY idx_device_type (device_id, account_type);
