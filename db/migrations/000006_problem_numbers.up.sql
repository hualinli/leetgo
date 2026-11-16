ALTER TABLE problem ADD COLUMN no integer UNIQUE;
CREATE SEQUENCE problem_no_seq OWNED BY problem.no;

-- Fast path for the public list, which only reads published problems in number order.
CREATE INDEX problem_published_no_idx ON problem (no) WHERE status = 'published';

WITH numbered AS (
    SELECT id, (SELECT COALESCE(max(no), 0) FROM problem)
        + row_number() OVER (ORDER BY created_at, id) AS n
    FROM problem
    WHERE status = 'published' AND no IS NULL
)
UPDATE problem p SET no = numbered.n FROM numbered WHERE numbered.id = p.id;

-- Continue after the highest backfilled number. On an empty table nextval must
-- still return 1, so the value is 1 with is_called=false rather than 0.
SELECT setval('problem_no_seq', COALESCE(max(no), 1), max(no) IS NOT NULL) FROM problem;

-- Published problems must show a stable display number. Drafts may leave it empty.
-- Added after the backfill so existing published rows already carry numbers.
ALTER TABLE problem ADD CONSTRAINT problem_published_no CHECK (status <> 'published' OR no IS NOT NULL);
