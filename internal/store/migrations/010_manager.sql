-- The manager is a conversation with another agent that decides what the user's
-- sessions do next. thread is that agent's id for it, empty before the first answer.
CREATE TABLE managers (
  project_id INTEGER PRIMARY KEY REFERENCES projects(id),
  thread     TEXT NOT NULL DEFAULT '',
  name       TEXT NOT NULL DEFAULT '',
  auto       INTEGER NOT NULL DEFAULT 0,
  asked_at   TEXT
);

-- What went back and forth. kind: report (a session to the manager), user (the
-- user to the manager), message (the manager to a session), note (the manager
-- to the user). status: proposed, queued, done, dropped or replaced.
CREATE TABLE relays (
  id         INTEGER PRIMARY KEY,
  project_id INTEGER NOT NULL REFERENCES projects(id),
  session_id INTEGER REFERENCES sessions(id),
  kind       TEXT NOT NULL,
  text       TEXT NOT NULL,
  status     TEXT NOT NULL,
  auto       INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  settled_at TEXT
);
CREATE INDEX relays_project ON relays(project_id, id);
