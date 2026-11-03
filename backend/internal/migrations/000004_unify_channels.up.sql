-- Unify lark_configs into channels + rule_channels join table

CREATE TABLE IF NOT EXISTS channels (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    name VARCHAR(255) NOT NULL,
    type VARCHAR(32) NOT NULL DEFAULT 'lark',
    webhook_url TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    last_test_at TIMESTAMPTZ,
    test_status VARCHAR(50) NOT NULL DEFAULT 'unknown',
    test_error TEXT
);

-- Preserve IDs from lark_configs
INSERT INTO channels (id, created_at, updated_at, deleted_at, name, type, webhook_url, is_default, description, enabled, last_test_at, test_status, test_error)
SELECT id, created_at, updated_at, deleted_at, name, 'lark', webhook_url, is_default, description, enabled, last_test_at, test_status, test_error
FROM lark_configs
ON CONFLICT (id) DO NOTHING;

SELECT setval(
    pg_get_serial_sequence('channels', 'id'),
    COALESCE((SELECT MAX(id) FROM channels), 1),
    (SELECT MAX(id) FROM channels) IS NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channels_name ON channels(name) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_channels_deleted_at ON channels(deleted_at);
CREATE INDEX IF NOT EXISTS idx_channels_type ON channels(type) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS rule_channels (
    rule_id BIGINT NOT NULL REFERENCES rules(id) ON DELETE CASCADE,
    channel_id BIGINT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    PRIMARY KEY (rule_id, channel_id)
);

CREATE INDEX IF NOT EXISTS idx_rule_channels_channel_id ON rule_channels(channel_id);

INSERT INTO rule_channels (rule_id, channel_id)
SELECT id, lark_config_id
FROM rules
WHERE lark_config_id IS NOT NULL
ON CONFLICT DO NOTHING;

DROP INDEX IF EXISTS idx_rules_lark_config_id;
ALTER TABLE rules DROP COLUMN IF EXISTS lark_config_id;

DROP TRIGGER IF EXISTS update_lark_configs_updated_at ON lark_configs;
DROP INDEX IF EXISTS idx_lark_configs_deleted_at;
DROP INDEX IF EXISTS idx_lark_configs_name;
DROP TABLE IF EXISTS lark_configs;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'update_channels_updated_at') THEN
        CREATE TRIGGER update_channels_updated_at
            BEFORE UPDATE ON channels
            FOR EACH ROW
            EXECUTE FUNCTION update_updated_at_column();
    END IF;
END
$$;
