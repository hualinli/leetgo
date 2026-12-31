BEGIN;

CREATE TABLE hack_candidate (
    id char(26) PRIMARY KEY,
    problem_id char(26) NOT NULL REFERENCES problem (id) ON DELETE CASCADE,
    problem_version_id char(26) NOT NULL REFERENCES problem_version (id) ON DELETE CASCADE,
    submission_id char(26) NOT NULL REFERENCES submission (id) ON DELETE CASCADE,
    submitted_by uuid NOT NULL REFERENCES users (id),
    input text NOT NULL,
    expected_output text NOT NULL,
    actual_output text NOT NULL,
    user_verdict varchar(8) NOT NULL,
    analysis text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'adopted', 'dismissed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    reviewed_at timestamptz
);

CREATE INDEX hack_candidate_status_created_idx ON hack_candidate (status, created_at DESC, id DESC);
CREATE INDEX hack_candidate_version_status_idx ON hack_candidate (problem_version_id, status);

COMMIT;
