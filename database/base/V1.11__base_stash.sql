CREATE TABLE IF NOT EXISTS stash (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    items          JSONB NOT NULL DEFAULT '[]'::jsonb,
    coin           JSONB NOT NULL DEFAULT '{"pp": 0, "gp": 0, "ep": 0, "sp": 0, "cp": 0}'::jsonb,
    revision       INTEGER NOT NULL DEFAULT 1,
    sa_owner_id    UUID NOT NULL,
    sa_created_by  UUID,
    sa_created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sa_updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sa_deleted_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_stash_owner ON stash (sa_owner_id) WHERE sa_deleted_at IS NULL;

COMMENT ON TABLE stash IS 'The party stash of a campaign, one per campaign: the loot and coin the DM drops in and the players take from into their own sheets';
COMMENT ON COLUMN stash.id IS 'The stash id';
COMMENT ON COLUMN stash.items IS 'The items in the stash, each in the shape a carried item of a character''s sheet inventory holds';
COMMENT ON COLUMN stash.coin IS 'The coin in the stash by denomination: pp, gp, ep, sp and cp, the shape of a sheet''s currency';
COMMENT ON COLUMN stash.revision IS 'The revision of the stash, raised by every write; a write that sends an older one than this is refused';
COMMENT ON COLUMN stash.sa_owner_id IS 'The organization of the campaign the stash belongs to';
COMMENT ON COLUMN stash.sa_created_by IS 'The user_claim of the DM who opened it';
COMMENT ON COLUMN stash.sa_created_at IS 'When the row was created';
COMMENT ON COLUMN stash.sa_updated_at IS 'When the row last changed';
COMMENT ON COLUMN stash.sa_deleted_at IS 'When the row was soft deleted, with its campaign';

SELECT claimius.upsert_table_info('public.stash');
