-- Unify lark_configs into channels + rule_channels.
-- Idempotent across: kkelk (lark_configs + rules.lark_config_id),
-- ELK Helper before 000004 (same shape), ELK Helper after 000004 (already channels).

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

CREATE TABLE IF NOT EXISTS rule_channels (
    rule_id BIGINT NOT NULL REFERENCES rules(id) ON DELETE CASCADE,
    channel_id BIGINT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    PRIMARY KEY (rule_id, channel_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_channels_name ON channels(name) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_rule_channels_channel_id ON rule_channels(channel_id);

DO $$
BEGIN
    IF to_regclass('public.lark_configs') IS NOT NULL THEN
        INSERT INTO channels (id, created_at, updated_at, deleted_at, name, type, webhook_url, is_default,
            description, enabled, last_test_at, test_status, test_error)
        SELECT id, created_at, updated_at, deleted_at, name, 'lark', webhook_url, is_default,
            description, enabled, last_test_at, test_status, test_error
        FROM lark_configs
        ON CONFLICT (id) DO NOTHING;

        PERFORM setval(pg_get_serial_sequence('channels', 'id'),
            COALESCE((SELECT MAX(id) FROM channels), 1),
            (SELECT MAX(id) FROM channels) IS NOT NULL);
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'rules' AND column_name = 'lark_config_id') THEN
        INSERT INTO rule_channels (rule_id, channel_id)
        SELECT r.id, r.lark_config_id
        FROM rules r JOIN channels c ON c.id = r.lark_config_id
        ON CONFLICT DO NOTHING;

        ALTER TABLE rules DROP COLUMN lark_config_id;
    END IF;
END
$$;

DROP TABLE IF EXISTS lark_configs;
