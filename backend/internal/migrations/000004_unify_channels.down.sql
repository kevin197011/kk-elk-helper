-- Restore lark_configs from channels (lark type only)

CREATE TABLE IF NOT EXISTS lark_configs (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,

    name VARCHAR(255) NOT NULL,
    webhook_url TEXT NOT NULL,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    last_test_at TIMESTAMPTZ,
    test_status VARCHAR(50) NOT NULL DEFAULT 'unknown',
    test_error TEXT
);

INSERT INTO lark_configs (id, created_at, updated_at, deleted_at, name, webhook_url, is_default, description, enabled, last_test_at, test_status, test_error)
SELECT id, created_at, updated_at, deleted_at, name, webhook_url, is_default, description, enabled, last_test_at, test_status, test_error
FROM channels
WHERE type = 'lark'
ON CONFLICT (id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('lark_configs', 'id'), COALESCE((SELECT MAX(id) FROM lark_configs), 1), true);

CREATE UNIQUE INDEX IF NOT EXISTS idx_lark_configs_name ON lark_configs(name) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_lark_configs_deleted_at ON lark_configs(deleted_at);

ALTER TABLE rules ADD COLUMN IF NOT EXISTS lark_config_id BIGINT REFERENCES lark_configs(id) ON DELETE SET NULL;

UPDATE rules r
SET lark_config_id = rc.channel_id
FROM (
    SELECT DISTINCT ON (rule_id) rule_id, channel_id
    FROM rule_channels
    ORDER BY rule_id, channel_id
) rc
WHERE r.id = rc.rule_id;

CREATE INDEX IF NOT EXISTS idx_rules_lark_config_id ON rules(lark_config_id);

DROP TRIGGER IF EXISTS update_channels_updated_at ON channels;
DROP TABLE IF EXISTS rule_channels;
DROP INDEX IF EXISTS idx_channels_type;
DROP INDEX IF EXISTS idx_channels_deleted_at;
DROP INDEX IF EXISTS idx_channels_name;
DROP TABLE IF EXISTS channels;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'update_lark_configs_updated_at') THEN
        CREATE TRIGGER update_lark_configs_updated_at
            BEFORE UPDATE ON lark_configs
            FOR EACH ROW
            EXECUTE FUNCTION update_updated_at_column();
    END IF;
END
$$;
