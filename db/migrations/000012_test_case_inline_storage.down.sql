BEGIN;

-- 回滚到旧约束前，清理仅内联存储的隐藏与边界用例。
DELETE FROM test_case WHERE kind <> 'sample' AND input_ref IS NULL;

ALTER TABLE test_case DROP CONSTRAINT test_case_check;
ALTER TABLE test_case RENAME COLUMN input TO sample_input;
ALTER TABLE test_case RENAME COLUMN expected TO sample_expected;
ALTER TABLE test_case ADD CONSTRAINT test_case_check CHECK (
    (kind = 'sample' AND sample_input IS NOT NULL AND sample_expected IS NOT NULL
        AND input_ref IS NULL AND expected_ref IS NULL)
    OR (kind <> 'sample' AND sample_input IS NULL AND sample_expected IS NULL
        AND input_ref IS NOT NULL AND expected_ref IS NOT NULL)
);

COMMIT;
