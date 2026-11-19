BEGIN;

CREATE TABLE judge_job (
    id char(26) PRIMARY KEY,
    submission_id char(26) NOT NULL UNIQUE REFERENCES submission (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE INDEX judge_job_unpublished_idx ON judge_job (created_at, id) WHERE published_at IS NULL;

INSERT INTO judge_job (id, submission_id, created_at)
SELECT id, id, created_at FROM submission WHERE state = 'queued';

COMMIT;
