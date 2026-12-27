-- link is the address of a chat the user carries the messages to by hand; empty
-- for a conversation kule can ask itself. copied_at is when its question was
-- last handed out.
ALTER TABLE managers ADD COLUMN link TEXT NOT NULL DEFAULT '';
ALTER TABLE managers ADD COLUMN copied_at TEXT;
