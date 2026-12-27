-- How a session's last turn ended: asks, waits or done, and in which words.
ALTER TABLE sessions ADD COLUMN outcome TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN outcome_text TEXT NOT NULL DEFAULT '';
