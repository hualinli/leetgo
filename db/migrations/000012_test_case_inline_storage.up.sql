BEGIN;

ALTER TABLE test_case DROP CONSTRAINT test_case_check;
ALTER TABLE test_case RENAME COLUMN sample_input TO input;
ALTER TABLE test_case RENAME COLUMN sample_expected TO expected;
ALTER TABLE test_case ADD CONSTRAINT test_case_check CHECK (
    (input IS NOT NULL AND expected IS NOT NULL AND input_ref IS NULL AND expected_ref IS NULL)
    OR (kind <> 'sample' AND input IS NULL AND expected IS NULL
        AND input_ref IS NOT NULL AND expected_ref IS NOT NULL)
);

COMMIT;
