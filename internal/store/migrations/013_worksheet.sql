-- The Excel file that says what is done in a project and what is left. kule only
-- writes into one it has made itself (own).
CREATE TABLE worksheets (
  project_id INTEGER PRIMARY KEY REFERENCES projects(id),
  path       TEXT NOT NULL,
  own        INTEGER NOT NULL DEFAULT 0
);

-- What the manager said about the work, in the order it has to be written into
-- kule's own file. Kept afterwards, so that a lost file can be made again. item
-- is the id of a row, empty for a new one.
CREATE TABLE work_updates (
  id         INTEGER PRIMARY KEY,
  project_id INTEGER NOT NULL REFERENCES projects(id),
  item       TEXT NOT NULL,
  area       TEXT NOT NULL,
  title      TEXT NOT NULL,
  status     TEXT NOT NULL,
  priority   TEXT NOT NULL,
  depends    TEXT NOT NULL,
  note       TEXT NOT NULL,
  created_at TEXT NOT NULL,
  written_at TEXT
);
CREATE INDEX work_updates_project ON work_updates(project_id, id);

-- What the manager has seen of the file: a JSON object from row to checksum.
ALTER TABLE managers ADD COLUMN told TEXT NOT NULL DEFAULT '';
