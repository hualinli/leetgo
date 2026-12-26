ALTER TABLE submission
    ADD COLUMN mode text NOT NULL DEFAULT 'stdin_stdout'
    CHECK (mode IN ('stdin_stdout', 'function'));

UPDATE problem_version
SET contract_json = (contract_json - 'mode') || jsonb_build_object(
    'modes',
    CASE
        WHEN contract_json->>'mode' = 'function'
             OR (
                 COALESCE(btrim(drivers->>'python'), '') <> ''
                 AND COALESCE(btrim(drivers->>'go'), '') <> ''
             )
            THEN '["stdin_stdout","function"]'::jsonb
        ELSE '["stdin_stdout"]'::jsonb
    END
);
