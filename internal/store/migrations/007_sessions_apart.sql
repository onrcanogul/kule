-- Sessions are no longer attached to tasks by hand; those that were go back,
-- and what they said is taken off tasks that never ran.
UPDATE tasks SET last_message = '', last_event_at = NULL WHERE started_at IS NULL
  AND id IN (SELECT task_id FROM sessions WHERE by_hand = 1);
UPDATE sessions SET task_id = NULL WHERE by_hand = 1;
ALTER TABLE sessions DROP COLUMN by_hand;
-- shelf is the user's word on where a session is shown: 1 current, -1 old, 0 undecided.
ALTER TABLE sessions ADD COLUMN shelf INTEGER NOT NULL DEFAULT 0;
ALTER TABLE sessions ADD COLUMN note TEXT NOT NULL DEFAULT '';
