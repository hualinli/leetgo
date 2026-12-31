CREATE TABLE user_problem_note (
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    problem_id CHAR(26)    NOT NULL REFERENCES problem (id) ON DELETE CASCADE,
    content    TEXT        NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, problem_id)
);
