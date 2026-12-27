-- Set while the user has to say whether finished tasks belong to the plan as it
-- reads now.
ALTER TABLE plans ADD COLUMN changed INTEGER NOT NULL DEFAULT 0;
