ALTER TABLE profile ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';

COMMENT ON COLUMN profile.description IS 'The player''s own free text shown under their name on their player page';
