BEGIN;

-- 降级后仍保持已下架的题目不可公开访问。
UPDATE problem SET status = 'draft' WHERE status = 'archived';

ALTER TABLE problem
    DROP CONSTRAINT problem_status_check,
    ADD CONSTRAINT problem_status_check CHECK (status IN ('draft', 'staging', 'published'));

COMMIT;
