DROP INDEX IF EXISTS submission_queued_created_at_idx;
DROP INDEX IF EXISTS submission_user_request_id_key;
ALTER TABLE submission DROP COLUMN IF EXISTS request_id;
