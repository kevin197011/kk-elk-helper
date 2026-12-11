CREATE TABLE IF NOT EXISTS es_configs (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    name VARCHAR(255) NOT NULL,
    url VARCHAR(1024) NOT NULL,
    username VARCHAR(255),
    password TEXT,
    password_enc TEXT,
    use_ssl BOOLEAN NOT NULL DEFAULT FALSE,
    skip_verify BOOLEAN NOT NULL DEFAULT FALSE,
    ca_certificate TEXT,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    last_test_at TIMESTAMPTZ,
    test_status VARCHAR(50) NOT NULL DEFAULT 'unknown',
    test_error TEXT
);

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

CREATE TABLE IF NOT EXISTS rules (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    name VARCHAR(255) NOT NULL,
    index_pattern VARCHAR(512) NOT NULL,
    queries TEXT,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    interval INTEGER NOT NULL DEFAULT 60,
    es_config_id BIGINT REFERENCES es_configs(id) ON DELETE SET NULL,
    lark_webhook TEXT,
    lark_config_id BIGINT REFERENCES lark_configs(id) ON DELETE SET NULL,
    description TEXT,
    last_run_time TIMESTAMPTZ,
    run_count BIGINT NOT NULL DEFAULT 0,
    alert_count BIGINT NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS alerts (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    rule_id BIGINT NOT NULL REFERENCES rules(id) ON DELETE CASCADE,
    index_name VARCHAR(512) NOT NULL,
    log_count INTEGER NOT NULL DEFAULT 0,
    logs TEXT,
    time_range VARCHAR(100),
    status VARCHAR(50) NOT NULL DEFAULT 'sent',
    error_msg TEXT
);

CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    username VARCHAR(255) NOT NULL,
    password VARCHAR(255),
    email VARCHAR(255),
    role VARCHAR(50) NOT NULL DEFAULT 'viewer',
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    auth_source VARCHAR(64) NOT NULL DEFAULT 'local'
);

CREATE TABLE IF NOT EXISTS system_configs (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    key VARCHAR(255) NOT NULL,
    value TEXT,
    description TEXT
);

CREATE TABLE IF NOT EXISTS sso_providers (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    type VARCHAR(32) NOT NULL DEFAULT 'oidc',
    name VARCHAR(255) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    config_json TEXT NOT NULL DEFAULT '{}'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_es_configs_name ON es_configs(name) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_lark_configs_name ON lark_configs(name) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_rules_name ON rules(name) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users(username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_system_configs_key ON system_configs(key) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_alerts_rule_created ON alerts(rule_id, created_at);
CREATE INDEX IF NOT EXISTS idx_sso_providers_enabled ON sso_providers(enabled) WHERE deleted_at IS NULL;

INSERT INTO system_configs (key, value, description)
SELECT 'cleanup_config', '{"enabled":false,"hour":3,"minute":0,"retention_days":30,"last_execution_status":"never"}', '告警数据自动清理配置'
WHERE NOT EXISTS (SELECT 1 FROM system_configs WHERE key = 'cleanup_config' AND deleted_at IS NULL);
