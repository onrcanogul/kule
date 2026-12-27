-- Whether the agent's own session list has it: 1 yes, 0 not known, -1 archived.
ALTER TABLE sessions ADD COLUMN listed INTEGER NOT NULL DEFAULT 0;
UPDATE sessions SET status = 'idle', reason = '' WHERE reason = 'turn_ended';
