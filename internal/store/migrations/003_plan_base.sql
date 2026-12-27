-- The branch that tasks start from when they build on no other task; empty for
-- the project's main branch.
ALTER TABLE plans ADD COLUMN base TEXT NOT NULL DEFAULT '';
