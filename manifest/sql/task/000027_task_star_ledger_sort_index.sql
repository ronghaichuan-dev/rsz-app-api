-- 星星流水按日期范围筛选并使用 (created_at,id) 稳定游标分页。
-- 新索引覆盖 member_id + created_at + id 的过滤与排序，避免页内回表排序。
ALTER TABLE task_star_ledger
    ADD KEY idx_member_created_id (member_id, created_at, id);
