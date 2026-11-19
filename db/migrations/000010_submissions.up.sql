CREATE TABLE submission (
    id char(26) PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id),
    problem_id char(26) NOT NULL,
    problem_version_id char(26) NOT NULL,
    lang varchar(16) NOT NULL,
    code text NOT NULL,
    state text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'compiling', 'running', 'judged', 'failed')),
    verdict text CHECK (verdict IN ('AC', 'WA', 'TLE', 'MLE', 'RE', 'CE', 'SE')),
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (problem_id, problem_version_id) REFERENCES problem_version (problem_id, id)
);

CREATE INDEX submission_user_created_idx ON submission (user_id, created_at DESC, id DESC);
