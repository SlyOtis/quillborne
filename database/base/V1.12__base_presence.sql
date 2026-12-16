CREATE UNLOGGED TABLE IF NOT EXISTS stream_presence (
    topic       TEXT NOT NULL,
    user_id     UUID NOT NULL,
    origin      UUID NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (topic, user_id, origin)
);

CREATE INDEX IF NOT EXISTS idx_stream_presence_origin ON stream_presence (origin);
CREATE INDEX IF NOT EXISTS idx_stream_presence_expires ON stream_presence (expires_at);

COMMENT ON TABLE stream_presence IS 'Who holds a live stream open on a topic, one lease per service instance; written by the broker after the stream''s read check, renewed while the stream is open and swept once expired; never read for access and not registered with claimius';
COMMENT ON COLUMN stream_presence.topic IS 'The broker topic the stream follows, such as campaign:<id>';
COMMENT ON COLUMN stream_presence.user_id IS 'The player holding the stream open';
COMMENT ON COLUMN stream_presence.origin IS 'The service instance that holds the stream';
COMMENT ON COLUMN stream_presence.expires_at IS 'When the lease lapses unless its instance renews it';
