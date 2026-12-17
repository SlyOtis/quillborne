ALTER TYPE resource_kind ADD VALUE IF NOT EXISTS 'hidden';

COMMENT ON TYPE resource_kind IS 'The five kinds of lore a player or a campaign keeps, and hidden, a guarded part of a page';
