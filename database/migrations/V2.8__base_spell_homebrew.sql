ALTER TABLE spell ADD COLUMN IF NOT EXISTS is_homebrew BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN spell.is_homebrew IS 'Whether a player made the spell by hand in the spell builder, unset for one imported from a source';
