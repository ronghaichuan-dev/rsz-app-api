-- 原型 C 类缺字段补齐：奖励描述、成员性别、任务惩罚开关、重复按次数结束。

-- C1 奖励描述（可选）
ALTER TABLE task_reward_definition ADD COLUMN description VARCHAR(256) NOT NULL DEFAULT '' COMMENT '奖励描述' AFTER name;

-- C2 成员性别（决定虚拟形象展示）
ALTER TABLE task_circle_member ADD COLUMN gender VARCHAR(16) NOT NULL DEFAULT '' COMMENT '性别：male男/female女/空未设置' AFTER display_name;

-- C4 惩罚开关（关闭时不扣惩罚星；已有的 penalty_stars>0 任务默认开启）
ALTER TABLE task_definition ADD COLUMN penalty_enabled TINYINT NOT NULL DEFAULT 1 COMMENT '惩罚开关：1开启/0关闭' AFTER penalty_stars;

-- C3 重复按次数结束（0表示不按次数限制，仅按 end_date）
ALTER TABLE task_definition ADD COLUMN repeat_end_count INT NOT NULL DEFAULT 0 COMMENT '重复按次数结束：大于0时生成指定数量实例' AFTER repeat_config;
