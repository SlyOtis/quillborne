ALTER TABLE resource DROP COLUMN IF EXISTS share_users, DROP COLUMN IF EXISTS share_campaigns, DROP COLUMN IF EXISTS reader_claim_id;
ALTER TABLE song DROP COLUMN IF EXISTS share_users, DROP COLUMN IF EXISTS share_campaigns, DROP COLUMN IF EXISTS reader_claim_id;
ALTER TABLE encounter DROP COLUMN IF EXISTS share_users, DROP COLUMN IF EXISTS share_campaigns, DROP COLUMN IF EXISTS reader_claim_id;
