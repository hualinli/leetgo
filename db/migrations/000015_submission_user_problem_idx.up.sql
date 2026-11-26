CREATE INDEX submission_user_problem_created_idx
    ON submission (user_id, problem_id, created_at DESC, id DESC);
