CREATE TABLE IF NOT EXISTS spell (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL,
    is_public         BOOLEAN NOT NULL DEFAULT FALSE,
    name              TEXT NOT NULL DEFAULT '',
    level             INTEGER NOT NULL DEFAULT 0,
    casting_time      TEXT NOT NULL DEFAULT '',
    range_area        TEXT NOT NULL DEFAULT '',
    components        TEXT[] NOT NULL DEFAULT '{}',
    material          TEXT NOT NULL DEFAULT '',
    duration          TEXT NOT NULL DEFAULT '',
    is_concentration  BOOLEAN NOT NULL DEFAULT FALSE,
    is_ritual         BOOLEAN NOT NULL DEFAULT FALSE,
    is_homebrew       BOOLEAN NOT NULL DEFAULT FALSE,
    school            TEXT NOT NULL DEFAULT '',
    attack_save       TEXT NOT NULL DEFAULT '',
    damage_effect     TEXT NOT NULL DEFAULT '',
    description       TEXT NOT NULL DEFAULT '',
    higher_levels     TEXT NOT NULL DEFAULT '',
    tags              TEXT[] NOT NULL DEFAULT '{}',
    classes           TEXT[] NOT NULL DEFAULT '{}',
    source            TEXT NOT NULL DEFAULT '',
    source_page       INTEGER NOT NULL DEFAULT 0,
    source_url        TEXT NOT NULL DEFAULT '',
    sa_owner_id       UUID NOT NULL,
    sa_created_by     UUID,
    sa_created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sa_updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sa_deleted_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_spell_user ON spell (user_id);

COMMENT ON TABLE spell IS 'A spell as its stat block reads: a player''s own when kept by Knights of the Cauldron, a campaign''s when its organization owns it, and added to a character sheet by id';
COMMENT ON COLUMN spell.id IS 'The spell id';
COMMENT ON COLUMN spell.user_id IS 'The player who wrote it';
COMMENT ON COLUMN spell.is_public IS 'Whether every signed in player reads it';
COMMENT ON COLUMN spell.name IS 'The spell name';
COMMENT ON COLUMN spell.level IS 'The spell level, 0 for a cantrip';
COMMENT ON COLUMN spell.casting_time IS 'The casting time as written, 1 Action or 1 Bonus Action';
COMMENT ON COLUMN spell.range_area IS 'The range and area as written, 120 ft. or Self (15 ft. cone)';
COMMENT ON COLUMN spell.components IS 'The components, each of V, S and M';
COMMENT ON COLUMN spell.material IS 'What the material component names';
COMMENT ON COLUMN spell.duration IS 'The duration as written, Instantaneous or 1 Minute';
COMMENT ON COLUMN spell.is_concentration IS 'Whether the spell needs concentration';
COMMENT ON COLUMN spell.is_ritual IS 'Whether the spell can be cast as a ritual';
COMMENT ON COLUMN spell.school IS 'The school of magic';
COMMENT ON COLUMN spell.attack_save IS 'The attack or the saving throw, Ranged or WIS Save';
COMMENT ON COLUMN spell.damage_effect IS 'The damage type or the effect, Radiant or Healing';
COMMENT ON COLUMN spell.description IS 'What the spell does, as a block document';
COMMENT ON COLUMN spell.higher_levels IS 'What casting it with a higher slot changes';
COMMENT ON COLUMN spell.tags IS 'The spell tags, Damage or Buff';
COMMENT ON COLUMN spell.classes IS 'The classes and subclasses the spell is available for';
COMMENT ON COLUMN spell.source IS 'The book it comes from';
COMMENT ON COLUMN spell.source_page IS 'The page in that book, 0 when unknown';
COMMENT ON COLUMN spell.source_url IS 'The address it was read from';
COMMENT ON COLUMN spell.sa_owner_id IS 'The owning organization: the campaign, or Knights of the Cauldron for a player''s own';
COMMENT ON COLUMN spell.sa_created_by IS 'The user_claim of the creator';
COMMENT ON COLUMN spell.sa_created_at IS 'When the row was created';
COMMENT ON COLUMN spell.sa_updated_at IS 'When the row last changed';
COMMENT ON COLUMN spell.sa_deleted_at IS 'When the row was soft deleted';

SELECT claimius.upsert_table_info('public.spell');
