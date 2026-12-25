ALTER TABLE submission ADD COLUMN request_id varchar(64);

CREATE UNIQUE INDEX submission_user_request_id_key
    ON submission (user_id, request_id)
    WHERE request_id IS NOT NULL;

CREATE INDEX submission_queued_created_at_idx
    ON submission (created_at, id)
    WHERE state = 'queued';
