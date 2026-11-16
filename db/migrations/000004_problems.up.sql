CREATE TABLE problem (
    id char(26) PRIMARY KEY,
    slug varchar(64) NOT NULL UNIQUE,
    title varchar(128) NOT NULL,
    difficulty smallint NOT NULL CHECK (difficulty BETWEEN 1 AND 3),
    tags jsonb NOT NULL DEFAULT '[]',
    current_version_id char(26),
    status text NOT NULL CHECK (status IN ('draft', 'staging', 'published')),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (status <> 'published' OR current_version_id IS NOT NULL)
);

CREATE TABLE problem_version (
    id char(26) PRIMARY KEY,
    problem_id char(26) NOT NULL REFERENCES problem (id),
    ver integer NOT NULL CHECK (ver > 0),
    statement_md text NOT NULL,
    contract_json jsonb NOT NULL,
    time_limit_ms integer NOT NULL CHECK (time_limit_ms > 0),
    memory_limit_kb integer NOT NULL CHECK (memory_limit_kb > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (problem_id, ver),
    UNIQUE (problem_id, id)
);

ALTER TABLE problem ADD CONSTRAINT problem_current_version_fk
    FOREIGN KEY (id, current_version_id) REFERENCES problem_version (problem_id, id);

CREATE TABLE test_case (
    id char(26) PRIMARY KEY,
    problem_version_id char(26) NOT NULL REFERENCES problem_version (id),
    kind text NOT NULL CHECK (kind IN ('sample', 'hidden', 'edge')),
    ordinal integer NOT NULL CHECK (ordinal > 0),
    sample_input text,
    sample_expected text,
    input_ref varchar(256),
    expected_ref varchar(256),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (problem_version_id, kind, ordinal),
    CHECK (
        (kind = 'sample' AND sample_input IS NOT NULL AND sample_expected IS NOT NULL
            AND input_ref IS NULL AND expected_ref IS NULL)
        OR (kind <> 'sample' AND sample_input IS NULL AND sample_expected IS NULL
            AND input_ref IS NOT NULL AND expected_ref IS NOT NULL)
    )
);
