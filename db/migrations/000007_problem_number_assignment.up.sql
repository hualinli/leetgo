-- Assign the display number the first time a problem is published. Doing this
-- in the database keeps every publish path (present and future) consistent and
-- lets drafts stay unnumbered.
--
-- Kept in its own migration because 000006 may already be applied in existing
-- databases; editing an applied migration does not re-run it.
CREATE OR REPLACE FUNCTION assign_problem_no() RETURNS trigger AS $$
BEGIN
    IF NEW.status = 'published' AND NEW.no IS NULL THEN
        NEW.no := nextval('problem_no_seq');
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS problem_assign_no ON problem;
CREATE TRIGGER problem_assign_no
    BEFORE INSERT OR UPDATE OF status, no ON problem
    FOR EACH ROW EXECUTE FUNCTION assign_problem_no();

-- 0 is not a valid display number: the list cursor starts at 0 and would skip it.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'problem_no_positive' AND conrelid = 'problem'::regclass
    ) THEN
        ALTER TABLE problem ADD CONSTRAINT problem_no_positive CHECK (no IS NULL OR no > 0);
    END IF;
END;
$$;
