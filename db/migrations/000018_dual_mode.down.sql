UPDATE problem_version
SET contract_json = (contract_json - 'modes') || jsonb_build_object(
    'mode',
    CASE
        WHEN contract_json->'modes' ? 'function' THEN 'function'
        ELSE 'stdin_stdout'
    END
);

ALTER TABLE submission DROP COLUMN mode;
