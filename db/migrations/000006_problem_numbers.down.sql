ALTER TABLE problem DROP CONSTRAINT IF EXISTS problem_published_no;
DROP INDEX IF EXISTS problem_published_no_idx;
ALTER TABLE problem DROP COLUMN IF EXISTS no;
DROP SEQUENCE IF EXISTS problem_no_seq;
