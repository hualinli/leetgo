BEGIN;

CREATE TABLE authoring_job (
    id char(26) PRIMARY KEY,
    created_by uuid NOT NULL REFERENCES users (id),
    prompt text NOT NULL,
    difficulty smallint NOT NULL CHECK (difficulty BETWEEN 1 AND 3),
    tags jsonb NOT NULL DEFAULT '[]',
    extra_notes text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'queued' CHECK (status IN (
        'queued', 'running', 'ready_for_review', 'needs_review', 'published', 'failed', 'discarded'
    )),
    current_stage text NOT NULL DEFAULT 'queued',
    repair_rounds integer NOT NULL DEFAULT 0 CHECK (repair_rounds >= 0),
    published_at timestamptz,
    draft_json jsonb,
    report_json jsonb,
    error_message text NOT NULL DEFAULT '',
    published_problem_id char(26) REFERENCES problem (id),
    published_slug varchar(64) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz
);

CREATE INDEX authoring_job_unpub_idx
    ON authoring_job (created_at, id)
    WHERE published_at IS NULL;

CREATE INDEX authoring_job_created_idx
    ON authoring_job (created_at DESC, id DESC);

COMMIT;
