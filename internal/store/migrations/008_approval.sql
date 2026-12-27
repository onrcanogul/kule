-- approval says what may run without asking in a project: ask, safe or all.
ALTER TABLE projects ADD COLUMN approval TEXT NOT NULL DEFAULT 'ask';
