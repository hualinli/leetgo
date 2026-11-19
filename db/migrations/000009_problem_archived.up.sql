ALTER TABLE problem
    DROP CONSTRAINT problem_status_check,
    ADD CONSTRAINT problem_status_check CHECK (status IN ('draft', 'staging', 'published', 'archived'));
