-- What was decided for a project, by the manager or the user. A decision is never
-- deleted: one that was changed or taken back keeps its place with settled_at.
-- replaced_by is the decision that took its place, empty for one taken back.
CREATE TABLE decisions (
  id          INTEGER PRIMARY KEY,
  project_id  INTEGER NOT NULL REFERENCES projects(id),
  text        TEXT NOT NULL,
  why         TEXT NOT NULL DEFAULT '',
  by_user     INTEGER NOT NULL DEFAULT 0,
  created_at  TEXT NOT NULL,
  settled_at  TEXT,
  replaced_by INTEGER REFERENCES decisions(id)
);
CREATE INDEX decisions_project ON decisions(project_id, id);
