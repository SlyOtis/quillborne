ALTER TABLE character ADD COLUMN IF NOT EXISTS revision INTEGER NOT NULL DEFAULT 1;

COMMENT ON COLUMN character.revision IS 'The revision of the sheet, raised by every write; a write that sends an older one than this is refused';
