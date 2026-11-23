BEGIN;

ALTER TABLE submission
    DROP CONSTRAINT submission_verdict_check,
    ADD CONSTRAINT submission_verdict_check CHECK (verdict IN ('AC', 'WA', 'TLE', 'MLE', 'OLE', 'RE', 'CE', 'SE')),
    ADD COLUMN time_ms integer CHECK (time_ms >= 0),
    ADD COLUMN memory_kb integer CHECK (memory_kb >= 0),
    ADD COLUMN passed_cases integer CHECK (passed_cases >= 0),
    ADD COLUMN total_cases integer CHECK (total_cases >= 0),
    ADD COLUMN compile_output text,
    ADD COLUMN failed_case jsonb,
    ADD COLUMN judged_at timestamptz,
    ADD CONSTRAINT submission_cases_check CHECK (
        passed_cases IS NULL OR total_cases IS NULL OR passed_cases <= total_cases
    );

-- 为已存在的终态记录补齐 judged_at（兼容从 v13 回滚后再升级的场景）。
UPDATE submission
SET judged_at = created_at
WHERE state IN ('judged', 'failed') AND judged_at IS NULL;

ALTER TABLE submission
    ADD CONSTRAINT submission_result_state_check CHECK (
        (state IN ('queued', 'compiling', 'running') AND verdict IS NULL AND judged_at IS NULL)
        OR (state = 'judged' AND verdict IN ('AC', 'WA', 'TLE', 'MLE', 'OLE', 'RE', 'CE') AND judged_at IS NOT NULL)
        OR (state = 'failed' AND verdict = 'SE' AND judged_at IS NOT NULL)
    );

COMMIT;
