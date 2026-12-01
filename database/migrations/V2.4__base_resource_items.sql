DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_enum e JOIN pg_type t ON t.oid = e.enumtypid
        WHERE t.typname = 'resource_kind' AND e.enumlabel IN ('weapons', 'armor')
    ) THEN
        RETURN;
    END IF;

    UPDATE resource r SET
        kind = 'items',
        fields = (r.fields - 'damage' - 'damage_kind' - 'reach') || jsonb_build_object(
            'category', 'weapon',
            'subtype', COALESCE(r.fields -> 'subtype', '""'::jsonb),
            'rarity', COALESCE(r.fields -> 'rarity', '"common"'::jsonb),
            'attunement', COALESCE(r.fields -> 'attunement', 'false'::jsonb),
            'attuned_by', COALESCE(r.fields -> 'attuned_by', '""'::jsonb),
            'consumable', false,
            'weight', COALESCE(r.fields -> 'weight', '0'::jsonb),
            'value', COALESCE(r.fields -> 'value', '0'::jsonb),
            'notes', CASE WHEN d.parsed IS NULL THEN to_jsonb(COALESCE(r.fields ->> 'damage', '')) ELSE COALESCE(r.fields -> 'notes', '""'::jsonb) END,
            'system', 'dnd5e',
            'grants', '{}'::jsonb,
            'properties', CASE WHEN d.parsed IS NULL THEN '{}'::jsonb ELSE jsonb_build_object('damage', jsonb_build_object(
                'amount', d.parsed[1]::int,
                'dice', d.parsed[2]::int,
                'type', COALESCE(NULLIF(r.fields ->> 'damage_kind', ''), 'slashing'),
                'bonus', 0)) END,
            'tags', CASE WHEN COALESCE(r.fields ->> 'reach', '') ~ '^[0-9]+(\.[0-9]+)?$' AND (r.fields ->> 'reach')::numeric > 5 AND NOT (d.tags ? 'reach')
                THEN d.tags || '["reach"]'::jsonb ELSE d.tags END)
    FROM (
        SELECT id,
            regexp_match(COALESCE(fields ->> 'damage', ''), '^\s*([0-9]+)\s*[dD]\s*([0-9]+)\s*$') AS parsed,
            CASE WHEN jsonb_typeof(fields -> 'tags') = 'array' THEN fields -> 'tags' ELSE '[]'::jsonb END AS tags
        FROM resource WHERE kind::text = 'weapons'
    ) d
    WHERE r.id = d.id;

    UPDATE resource r SET
        kind = 'items',
        fields = (r.fields - 'armor_class' - 'stealth_penalty') || jsonb_build_object(
            'category', 'armor',
            'subtype', COALESCE(r.fields -> 'subtype', '""'::jsonb),
            'rarity', COALESCE(r.fields -> 'rarity', '"common"'::jsonb),
            'attunement', COALESCE(r.fields -> 'attunement', 'false'::jsonb),
            'attuned_by', COALESCE(r.fields -> 'attuned_by', '""'::jsonb),
            'consumable', false,
            'weight', COALESCE(r.fields -> 'weight', '0'::jsonb),
            'value', COALESCE(r.fields -> 'value', '0'::jsonb),
            'notes', COALESCE(r.fields -> 'notes', '""'::jsonb),
            'system', 'dnd5e',
            'grants', '{}'::jsonb,
            'properties', jsonb_build_object(
                'armor', a.weight_class,
                'ac', jsonb_build_object(
                    'base', a.base,
                    'bonus', 0,
                    'dexModifier', a.weight_class IN ('light', 'medium'),
                    'maxDexBonus', CASE WHEN a.weight_class = 'medium' THEN 2 ELSE 0 END),
                'stealth', COALESCE((r.fields ->> 'stealth_penalty')::boolean, false)),
            'tags', CASE WHEN a.tags ? a.weight_class THEN a.tags ELSE a.tags || to_jsonb(a.weight_class) END)
    FROM (
        SELECT id,
            COALESCE(NULLIF(fields ->> 'category', ''), 'light') AS weight_class,
            CASE WHEN COALESCE(fields ->> 'armor_class', '') ~ '^[0-9]+$' THEN (fields ->> 'armor_class')::int ELSE 10 END AS base,
            CASE WHEN jsonb_typeof(fields -> 'tags') = 'array' THEN fields -> 'tags' ELSE '[]'::jsonb END AS tags
        FROM resource WHERE kind::text = 'armor'
    ) a
    WHERE r.id = a.id;

    ALTER TYPE resource_kind RENAME TO resource_kind_old;
    CREATE TYPE resource_kind AS ENUM ('entries', 'items', 'locations', 'maps', 'sessions');
    ALTER TABLE resource ALTER COLUMN kind TYPE resource_kind USING kind::text::resource_kind;
    DROP TYPE resource_kind_old;
    COMMENT ON TYPE resource_kind IS 'The five kinds of lore a player or a campaign keeps';
END $$;
