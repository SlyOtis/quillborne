CREATE UNIQUE INDEX IF NOT EXISTS idx_resource_parent_block ON resource (sa_parent_id, (fields ->> 'block')) WHERE kind = 'hidden' AND sa_deleted_at IS NULL;

COMMENT ON INDEX idx_resource_parent_block IS 'One live hidden row for each guarded block of a page, found by the page and the block id';
