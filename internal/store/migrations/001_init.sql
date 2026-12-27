CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL,
  path        TEXT NOT NULL UNIQUE,
  removed     INTEGER NOT NULL DEFAULT 0,
  opened_at   TEXT,
  created_at  TEXT NOT NULL
);

CREATE TABLE plans (
  id             INTEGER PRIMARY KEY,
  project_id     INTEGER NOT NULL UNIQUE REFERENCES projects(id),
  name           TEXT NOT NULL,
  file_hash      TEXT NOT NULL,
  file_settings  TEXT NOT NULL,
  max_parallel   INTEGER NOT NULL DEFAULT 3,
  auto_advance   INTEGER NOT NULL DEFAULT 1,
  auto_verify    INTEGER NOT NULL DEFAULT 1,
  run_state      TEXT NOT NULL DEFAULT 'idle',
  trusted_hash   TEXT NOT NULL DEFAULT '',
  started_at     TEXT,
  created_at     TEXT NOT NULL
);

CREATE TABLE tasks (
  id             INTEGER PRIMARY KEY,
  plan_id        INTEGER NOT NULL REFERENCES plans(id),
  key            TEXT NOT NULL,
  phase_key      TEXT NOT NULL,
  phase_name     TEXT NOT NULL,
  phase_position INTEGER NOT NULL,
  position       INTEGER NOT NULL,
  title          TEXT NOT NULL,
  prompt         TEXT NOT NULL,
  agent          TEXT NOT NULL,
  agent_override TEXT NOT NULL DEFAULT '',
  verify_cmd     TEXT NOT NULL DEFAULT '',
  status         TEXT NOT NULL DEFAULT 'blocked',
  status_reason  TEXT NOT NULL DEFAULT '',
  done_in_turn   INTEGER NOT NULL DEFAULT 0,
  removed        INTEGER NOT NULL DEFAULT 0,
  branch         TEXT NOT NULL DEFAULT '',
  base           TEXT NOT NULL DEFAULT '',
  worktree       TEXT NOT NULL DEFAULT '',
  tmux_name      TEXT NOT NULL DEFAULT '',
  last_message   TEXT NOT NULL DEFAULT '',
  since          TEXT,
  last_event_at  TEXT,
  started_at     TEXT,
  finished_at    TEXT,
  UNIQUE (plan_id, key)
);

CREATE TABLE task_deps (
  task_id   INTEGER NOT NULL REFERENCES tasks(id),
  needs_id  INTEGER NOT NULL REFERENCES tasks(id),
  position  INTEGER NOT NULL,
  PRIMARY KEY (task_id, needs_id)
);

CREATE TABLE sessions (
  id            INTEGER PRIMARY KEY,
  task_id       INTEGER REFERENCES tasks(id),
  agent         TEXT NOT NULL,
  agent_session TEXT NOT NULL,
  cwd           TEXT NOT NULL DEFAULT '',
  tmux_name     TEXT NOT NULL DEFAULT '',
  started_at    TEXT NOT NULL,
  ended_at      TEXT,
  UNIQUE (agent, agent_session)
);
CREATE INDEX sessions_task ON sessions(task_id, id);

-- Append only: no update or delete is ever issued against this table.
CREATE TABLE events (
  id          INTEGER PRIMARY KEY,
  uid         TEXT UNIQUE,
  received_at TEXT NOT NULL,
  agent       TEXT NOT NULL,
  session_id  INTEGER REFERENCES sessions(id),
  task_id     INTEGER REFERENCES tasks(id),
  kind        TEXT NOT NULL,
  summary     TEXT NOT NULL DEFAULT '',
  raw         TEXT NOT NULL
);
CREATE INDEX events_task ON events(task_id, id);
CREATE INDEX events_agent ON events(agent, received_at);

CREATE TRIGGER events_no_update BEFORE UPDATE ON events
BEGIN SELECT RAISE(ABORT, 'events is append only'); END;
CREATE TRIGGER events_no_delete BEFORE DELETE ON events
BEGIN SELECT RAISE(ABORT, 'events is append only'); END;

CREATE TABLE permission_requests (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER REFERENCES tasks(id),
  session_id  INTEGER REFERENCES sessions(id),
  tool_name   TEXT NOT NULL,
  detail      TEXT NOT NULL,
  raw         TEXT NOT NULL,
  decision    TEXT,
  created_at  TEXT NOT NULL,
  expires_at  TEXT NOT NULL,
  decided_at  TEXT
);
CREATE INDEX permission_open ON permission_requests(task_id) WHERE decision IS NULL;

CREATE TABLE verify_runs (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER NOT NULL REFERENCES tasks(id),
  command     TEXT NOT NULL,
  exit_code   INTEGER,
  summary     TEXT NOT NULL DEFAULT '',
  log_path    TEXT NOT NULL DEFAULT '',
  started_at  TEXT NOT NULL,
  finished_at TEXT
);
CREATE INDEX verify_task ON verify_runs(task_id, id);
