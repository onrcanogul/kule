-- A session the user attached to a task, as opposed to one kule opened for it.
ALTER TABLE sessions ADD COLUMN by_hand INTEGER NOT NULL DEFAULT 0;
UPDATE sessions SET by_hand = 1 WHERE task_id IN (SELECT id FROM tasks WHERE COALESCE(worktree, '') = '');
