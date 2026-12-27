BEGIN;

CREATE TABLE reference_solution (
    id char(26) PRIMARY KEY,
    problem_version_id char(26) NOT NULL REFERENCES problem_version (id) ON DELETE CASCADE,
    kind varchar(16) NOT NULL CHECK (kind IN ('optimal', 'brute')),
    lang varchar(16) NOT NULL CHECK (lang IN ('go', 'python')),
    code text NOT NULL,
    approved boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (problem_version_id, kind, lang)
);

CREATE INDEX reference_solution_version_approved_idx
    ON reference_solution (problem_version_id, approved, kind, lang);

CREATE TABLE llm_call (
    id char(26) PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    submission_id char(26) REFERENCES submission (id) ON DELETE SET NULL,
    problem_version_id char(26) REFERENCES problem_version (id) ON DELETE SET NULL,
    purpose varchar(32) NOT NULL,
    model varchar(128) NOT NULL,
    prompt_tokens integer NOT NULL DEFAULT 0 CHECK (prompt_tokens >= 0),
    completion_tokens integer NOT NULL DEFAULT 0 CHECK (completion_tokens >= 0),
    total_tokens integer NOT NULL DEFAULT 0 CHECK (total_tokens >= 0),
    latency_ms integer NOT NULL DEFAULT 0 CHECK (latency_ms >= 0),
    status varchar(16) NOT NULL CHECK (status IN ('ok', 'error', 'cancelled')),
    error_message text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX llm_call_user_created_idx ON llm_call (user_id, created_at DESC, id DESC);
CREATE INDEX llm_call_submission_created_idx ON llm_call (submission_id, created_at DESC, id DESC);

COMMIT;
