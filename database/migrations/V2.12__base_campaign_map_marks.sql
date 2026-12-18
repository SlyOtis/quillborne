ALTER TABLE campaign_map ADD COLUMN IF NOT EXISTS kind campaign_map_kind NOT NULL DEFAULT 'map';
ALTER TABLE campaign_map ADD COLUMN IF NOT EXISTS fields JSONB NOT NULL DEFAULT '{}'::jsonb;
ALTER TABLE campaign_map ADD COLUMN IF NOT EXISTS unit TEXT NOT NULL DEFAULT '';
ALTER TABLE campaign_map ADD COLUMN IF NOT EXISTS unit_per_px NUMERIC NOT NULL DEFAULT 0;
ALTER TABLE campaign_map ADD COLUMN IF NOT EXISTS grid NUMERIC NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_campaign_map_parent_kind ON campaign_map (sa_parent_id, kind);

COMMENT ON COLUMN campaign_map.kind IS 'map for a map, pin or area for a mark kept under the map it is placed on';
COMMENT ON COLUMN campaign_map.fields IS 'For a pin its position and for an area its shape on the map it is marked on, empty for a map';
COMMENT ON COLUMN campaign_map.unit IS 'The unit the map is measured in, empty when the map has no scale';
COMMENT ON COLUMN campaign_map.unit_per_px IS 'How many units one pixel of the map picture spans, 0 when the map has no scale';
COMMENT ON COLUMN campaign_map.grid IS 'The size of one grid cell in units, 0 when the map has no grid';
COMMENT ON INDEX idx_campaign_map_parent_kind IS 'The marks of a map, found by the map and the kind';
