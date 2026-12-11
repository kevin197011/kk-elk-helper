// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package store

import (
	"context"
	"time"

	"github.com/kevin197011/kkelk/internal/models"
)

// esCols coalesces nullable text so sqlx can scan into string fields.
const esCols = `id, created_at, updated_at, deleted_at, name, url,
	COALESCE(username, '') AS username, COALESCE(password, '') AS password,
	COALESCE(password_enc, '') AS password_enc, use_ssl, skip_verify,
	COALESCE(ca_certificate, '') AS ca_certificate, is_default,
	COALESCE(description, '') AS description, enabled, last_test_at,
	COALESCE(test_status, 'unknown') AS test_status, COALESCE(test_error, '') AS test_error`

func (s *Store) ListESConfigs(ctx context.Context) ([]models.ESConfig, error) {
	var list []models.ESConfig
	err := s.db.SelectContext(ctx, &list, `SELECT `+esCols+` FROM es_configs WHERE `+alive+` ORDER BY id ASC`)
	return list, err
}

func (s *Store) GetESConfig(ctx context.Context, id uint) (*models.ESConfig, error) {
	var c models.ESConfig
	err := s.db.GetContext(ctx, &c, `SELECT `+esCols+` FROM es_configs WHERE id=$1 AND `+alive, id)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (s *Store) GetESConfigByName(ctx context.Context, name string) (*models.ESConfig, error) {
	var c models.ESConfig
	err := s.db.GetContext(ctx, &c, `SELECT `+esCols+` FROM es_configs WHERE name=$1 AND `+alive, name)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (s *Store) GetDefaultESConfig(ctx context.Context) (*models.ESConfig, error) {
	var c models.ESConfig
	err := s.db.GetContext(ctx, &c, `SELECT `+esCols+` FROM es_configs WHERE is_default=true AND `+alive+` LIMIT 1`)
	if isNoRows(err) {
		err = s.db.GetContext(ctx, &c, `SELECT `+esCols+` FROM es_configs WHERE enabled=true AND `+alive+` ORDER BY id ASC LIMIT 1`)
	}
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (s *Store) CreateESConfig(ctx context.Context, c *models.ESConfig) error {
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	if c.TestStatus == "" {
		c.TestStatus = "unknown"
	}
	return s.db.QueryRowxContext(ctx, `
		INSERT INTO es_configs (created_at, updated_at, name, url, username, password, password_enc, use_ssl, skip_verify,
			ca_certificate, is_default, description, enabled, test_status, test_error)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) RETURNING id`,
		c.CreatedAt, c.UpdatedAt, c.Name, c.URL, c.Username, c.Password, c.PasswordEnc, c.UseSSL, c.SkipVerify,
		c.CACertificate, c.IsDefault, c.Description, c.Enabled, c.TestStatus, "",
	).Scan(&c.ID)
}

func (s *Store) UpdateESConfig(ctx context.Context, id uint, fields map[string]any) error {
	fields["updated_at"] = time.Now()
	q := `UPDATE es_configs SET updated_at=:updated_at`
	args := map[string]any{"id": id, "updated_at": fields["updated_at"]}
	for k, v := range fields {
		if k == "updated_at" {
			continue
		}
		q += `, ` + k + `=:` + k
		args[k] = v
	}
	q += ` WHERE id=:id AND deleted_at IS NULL`
	_, err := s.db.NamedExecContext(ctx, q, args)
	return err
}

func (s *Store) DeleteESConfig(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM es_configs WHERE id=$1`, id)
	return err
}

func (s *Store) UnsetDefaultES(ctx context.Context, exceptID uint) error {
	_, err := s.db.ExecContext(ctx, `UPDATE es_configs SET is_default=false WHERE is_default=true AND id<>$1 AND `+alive, exceptID)
	return err
}

func (s *Store) SetDefaultES(ctx context.Context, id uint) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE es_configs SET is_default=false WHERE is_default=true AND `+alive); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE es_configs SET is_default=true, updated_at=now() WHERE id=$1 AND `+alive, id)
	return err
}

func (s *Store) UpdateESTest(ctx context.Context, id uint, status, errMsg string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE es_configs SET last_test_at=now(), test_status=$1, test_error=$2, updated_at=now() WHERE id=$3`, status, errMsg, id)
	return err
}

// channelCols coalesces nullable text so sqlx can scan into string fields.
const channelCols = `id, created_at, updated_at, deleted_at, name, type, webhook_url, is_default,
	COALESCE(description, '') AS description, enabled, last_test_at,
	COALESCE(test_status, 'unknown') AS test_status, COALESCE(test_error, '') AS test_error`

func (s *Store) ListChannels(ctx context.Context) ([]models.Channel, error) {
	var list []models.Channel
	err := s.db.SelectContext(ctx, &list, `SELECT `+channelCols+` FROM channels WHERE `+alive+` ORDER BY id ASC`)
	return list, err
}

func (s *Store) GetChannel(ctx context.Context, id uint) (*models.Channel, error) {
	var c models.Channel
	err := s.db.GetContext(ctx, &c, `SELECT `+channelCols+` FROM channels WHERE id=$1 AND `+alive, id)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (s *Store) CreateChannel(ctx context.Context, c *models.Channel) error {
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	if c.TestStatus == "" {
		c.TestStatus = "unknown"
	}
	return s.db.QueryRowxContext(ctx, `
		INSERT INTO channels (created_at, updated_at, name, type, webhook_url, is_default, description, enabled, test_status, test_error)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		c.CreatedAt, c.UpdatedAt, c.Name, c.Type, c.WebhookURL, c.IsDefault, c.Description, c.Enabled, c.TestStatus, c.TestError,
	).Scan(&c.ID)
}

func (s *Store) UpdateChannel(ctx context.Context, id uint, c *models.Channel) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE channels SET updated_at=now(), name=$1, type=$2, webhook_url=$3, is_default=$4, description=$5, enabled=$6
		WHERE id=$7 AND `+alive, c.Name, c.Type, c.WebhookURL, c.IsDefault, c.Description, c.Enabled, id)
	return err
}

func (s *Store) DeleteChannel(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM channels WHERE id=$1`, id)
	return err
}

func (s *Store) UnsetDefaultChannel(ctx context.Context, exceptID uint) error {
	_, err := s.db.ExecContext(ctx, `UPDATE channels SET is_default=false WHERE is_default=true AND id<>$1 AND `+alive, exceptID)
	return err
}

func (s *Store) SetDefaultChannel(ctx context.Context, id uint) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE channels SET is_default=false WHERE is_default=true AND `+alive); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE channels SET is_default=true, updated_at=now() WHERE id=$1 AND `+alive, id)
	return err
}

func (s *Store) UpdateChannelTest(ctx context.Context, id uint, status, errMsg string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE channels SET last_test_at=now(), test_status=$1, test_error=$2, updated_at=now() WHERE id=$3`, status, errMsg, id)
	return err
}

func (s *Store) GetSystemConfig(ctx context.Context, key string) (*models.SystemConfig, error) {
	var c models.SystemConfig
	err := s.db.GetContext(ctx, &c, `SELECT * FROM system_configs WHERE key=$1 AND `+alive, key)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (s *Store) UpsertSystemConfig(ctx context.Context, key, value, desc string) error {
	existing, err := s.GetSystemConfig(ctx, key)
	if err == ErrNotFound {
		_, err = s.db.ExecContext(ctx, `
			INSERT INTO system_configs (created_at, updated_at, key, value, description) VALUES (now(), now(), $1,$2,$3)`,
			key, value, desc)
		return err
	}
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE system_configs SET value=$1, updated_at=now() WHERE id=$2`, value, existing.ID)
	return err
}

func (s *Store) ListSSOProviders(ctx context.Context) ([]models.SSOProvider, error) {
	var list []models.SSOProvider
	err := s.db.SelectContext(ctx, &list, `SELECT * FROM sso_providers WHERE `+alive+` ORDER BY id ASC`)
	return list, err
}

func (s *Store) GetSSOProvider(ctx context.Context, id uint) (*models.SSOProvider, error) {
	var p models.SSOProvider
	err := s.db.GetContext(ctx, &p, `SELECT * FROM sso_providers WHERE id=$1 AND `+alive, id)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	return &p, err
}

func (s *Store) CreateSSOProvider(ctx context.Context, p *models.SSOProvider) error {
	now := time.Now()
	p.CreatedAt = now
	p.UpdatedAt = now
	return s.db.QueryRowxContext(ctx, `
		INSERT INTO sso_providers (created_at, updated_at, type, name, enabled, config_json)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		p.CreatedAt, p.UpdatedAt, p.Type, p.Name, p.Enabled, p.ConfigJSON,
	).Scan(&p.ID)
}

func (s *Store) UpdateSSOProvider(ctx context.Context, p *models.SSOProvider) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE sso_providers SET updated_at=now(), type=$1, name=$2, enabled=$3, config_json=$4
		WHERE id=$5 AND `+alive, p.Type, p.Name, p.Enabled, p.ConfigJSON, p.ID)
	return err
}

func (s *Store) DeleteSSOProvider(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sso_providers WHERE id=$1`, id)
	return err
}
