BEGIN;

-- 降级前将旧约束不支持的 OLE 归并为 RE。
UPDATE submission SET verdict = 'RE' WHERE verdict = 'OLE';

ALTER TABLE submission
    DROP CONSTRAINT submission_result_state_check,
    DROP CONSTRAINT submission_cases_check,
    DROP COLUMN judged_at,
    DROP COLUMN failed_case,
    DROP COLUMN compile_output,
    DROP COLUMN total_cases,
    DROP COLUMN passed_cases,
    DROP COLUMN memory_kb,
    DROP COLUMN time_ms,
    DROP CONSTRAINT submission_verdict_check,
    ADD CONSTRAINT submission_verdict_check CHECK (verdict IN ('AC', 'WA', 'TLE', 'MLE', 'RE', 'CE', 'SE'));

COMMIT;
