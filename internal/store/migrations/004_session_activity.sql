-- What a session is called and what it is doing, for sessions of no task.
ALTER TABLE sessions ADD COLUMN title TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN status TEXT NOT NULL DEFAULT 'waiting';
ALTER TABLE sessions ADD COLUMN reason TEXT NOT NULL DEFAULT 'turn_ended';
ALTER TABLE sessions ADD COLUMN seen_at TEXT;
UPDATE sessions SET
  seen_at = COALESCE((SELECT MAX(received_at) FROM events WHERE session_id = sessions.id), started_at),
  title = COALESCE((SELECT json_extract(raw, '$.session_title') FROM events
    WHERE kind = 'raw' AND json_valid(raw) AND json_extract(raw, '$.session_id') = sessions.agent_session
      AND json_extract(raw, '$.session_title') <> '' ORDER BY id DESC LIMIT 1), '');
