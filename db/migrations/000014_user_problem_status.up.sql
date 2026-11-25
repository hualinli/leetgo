BEGIN;

CREATE TABLE user_problem_status (
    user_id uuid NOT NULL REFERENCES users (id),
    problem_id char(26) NOT NULL REFERENCES problem (id),
    status text NOT NULL CHECK (status IN ('attempted', 'solved')),
    first_ac_at timestamptz,
    PRIMARY KEY (user_id, problem_id),
    CONSTRAINT user_problem_status_solved_check CHECK (
        (status = 'attempted' AND first_ac_at IS NULL)
        OR (status = 'solved' AND first_ac_at IS NOT NULL)
    )
);

-- 仅从已判终态（state = 'judged'）回填历史做题状态，排除 queued 与系统失败 SE。
INSERT INTO user_problem_status (user_id, problem_id, status, first_ac_at)
SELECT user_id,
       problem_id,
       CASE WHEN bool_or(verdict = 'AC') THEN 'solved' ELSE 'attempted' END,
       MIN(judged_at) FILTER (WHERE verdict = 'AC')
FROM submission
WHERE state = 'judged'
GROUP BY user_id, problem_id;

COMMIT;
