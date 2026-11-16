DROP TRIGGER IF EXISTS problem_assign_no ON problem;
DROP FUNCTION IF EXISTS assign_problem_no();
ALTER TABLE problem DROP CONSTRAINT IF EXISTS problem_no_positive;
