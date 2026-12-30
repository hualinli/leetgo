BEGIN;

CREATE TABLE user_problem_favorite (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    problem_id char(26) NOT NULL REFERENCES problem (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, problem_id)
);

CREATE INDEX user_problem_favorite_user_created_idx
    ON user_problem_favorite (user_id, created_at DESC, problem_id DESC);

COMMIT;
