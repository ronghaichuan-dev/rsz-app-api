-- 旧版待兑现记录已经扣减星星，沿用原兑换时间补记兑现。
UPDATE task_reward_exchange
SET status = 'redeemed', handled_at = exchanged_at, updated_at = UNIX_TIMESTAMP()
WHERE status = 'pending';
