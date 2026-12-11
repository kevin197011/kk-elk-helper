// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package store

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/kevin197011/kkelk/internal/models"
)

// ruleCols coalesces nullable text so sqlx can scan into string fields.
const ruleCols = `id, created_at, updated_at, deleted_at, name, index_pattern, queries, enabled, interval,
	es_config_id, COALESCE(lark_webhook, '') AS lark_webhook, COALESCE(description, '') AS description,
	last_run_time, run_count, alert_count`

func (s *Store) attachRuleRefs(ctx context.Context, rules []models.Rule) error {
	if len(rules) == 0 {
		return nil
	}
	ids := make([]uint, len(rules))
	for i := range rules {
		ids[i] = rules[i].ID
		rules[i].ChannelIDs = []uint{}
		if rules[i].ESConfigID != nil {
			if cfg, err := s.GetESConfig(ctx, *rules[i].ESConfigID); err == nil {
				rules[i].ESConfig = cfg
			}
		}
	}
	q, args, err := sqlx.In(`SELECT rc.rule_id, `+channelCols+` FROM rule_channels rc
		JOIN channels ON channels.id = rc.channel_id
		WHERE rc.rule_id IN (?) AND channels.deleted_at IS NULL ORDER BY channels.id`, ids)
	if err != nil {
		return err
	}
	var rows []struct {
		RuleID uint `db:"rule_id"`
		models.Channel
	}
	if err := s.db.SelectContext(ctx, &rows, s.db.Rebind(q), args...); err != nil {
		return err
	}
	byRule := make(map[uint][]models.Channel, len(rules))
	for _, row := range rows {
		byRule[row.RuleID] = append(byRule[row.RuleID], row.Channel)
	}
	for i := range rules {
		for _, ch := range byRule[rules[i].ID] {
			rules[i].Channels = append(rules[i].Channels, ch)
			rules[i].ChannelIDs = append(rules[i].ChannelIDs, ch.ID)
		}
	}
	return nil
}

func (s *Store) ListRules(ctx context.Context) ([]models.Rule, error) {
	var list []models.Rule
	if err := s.db.SelectContext(ctx, &list, `SELECT `+ruleCols+` FROM rules WHERE `+alive+` ORDER BY id DESC`); err != nil {
		return nil, err
	}
	return list, s.attachRuleRefs(ctx, list)
}

func (s *Store) ListRulesPaged(ctx context.Context, page, pageSize int) ([]models.Rule, int64, error) {
	var total int64
	if err := s.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM rules WHERE `+alive); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	var list []models.Rule
	if err := s.db.SelectContext(ctx, &list,
		`SELECT `+ruleCols+` FROM rules WHERE `+alive+` ORDER BY id DESC LIMIT $1 OFFSET $2`, pageSize, offset); err != nil {
		return nil, 0, err
	}
	return list, total, s.attachRuleRefs(ctx, list)
}

func (s *Store) GetRule(ctx context.Context, id uint) (*models.Rule, error) {
	return s.getRuleWhere(ctx, `id=$1`, id)
}

func (s *Store) GetRuleByName(ctx context.Context, name string) (*models.Rule, error) {
	return s.getRuleWhere(ctx, `name=$1`, name)
}

func (s *Store) getRuleWhere(ctx context.Context, cond string, arg any) (*models.Rule, error) {
	var r models.Rule
	err := s.db.GetContext(ctx, &r, `SELECT `+ruleCols+` FROM rules WHERE `+cond+` AND `+alive, arg)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	list := []models.Rule{r}
	if err := s.attachRuleRefs(ctx, list); err != nil {
		return nil, err
	}
	return &list[0], nil
}

func (s *Store) ListEnabledRules(ctx context.Context) ([]models.Rule, error) {
	var list []models.Rule
	if err := s.db.SelectContext(ctx, &list, `SELECT `+ruleCols+` FROM rules WHERE enabled=true AND `+alive); err != nil {
		return nil, err
	}
	return list, s.attachRuleRefs(ctx, list)
}

func (s *Store) CreateRule(ctx context.Context, r *models.Rule) error {
	now := time.Now()
	r.CreatedAt = now
	r.UpdatedAt = now
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := tx.QueryRowxContext(ctx, `
		INSERT INTO rules (created_at, updated_at, name, index_pattern, queries, enabled, interval,
			es_config_id, lark_webhook, description, run_count, alert_count)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,0,0) RETURNING id`,
		r.CreatedAt, r.UpdatedAt, r.Name, r.IndexPattern, r.Queries, r.Enabled, r.Interval,
		r.ESConfigID, r.LarkWebhook, r.Description,
	).Scan(&r.ID); err != nil {
		return err
	}
	if err := setRuleChannels(ctx, tx, r.ID, r.ChannelIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpdateRule(ctx context.Context, id uint, r *models.Rule) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		UPDATE rules SET updated_at=now(), name=$1, index_pattern=$2, queries=$3, enabled=$4, interval=$5,
			es_config_id=$6, lark_webhook=$7, description=$8
		WHERE id=$9 AND `+alive,
		r.Name, r.IndexPattern, r.Queries, r.Enabled, r.Interval,
		r.ESConfigID, r.LarkWebhook, r.Description, id); err != nil {
		return err
	}
	if err := setRuleChannels(ctx, tx, id, r.ChannelIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func setRuleChannels(ctx context.Context, tx *sqlx.Tx, ruleID uint, channelIDs []uint) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM rule_channels WHERE rule_id=$1`, ruleID); err != nil {
		return err
	}
	for _, cid := range channelIDs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO rule_channels (rule_id, channel_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, ruleID, cid); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) DeleteRule(ctx context.Context, id uint) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM alerts WHERE rule_id=$1`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM rules WHERE id=$1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SetRuleEnabled(ctx context.Context, id uint, enabled bool) error {
	_, err := s.db.ExecContext(ctx, `UPDATE rules SET enabled=$1, updated_at=now() WHERE id=$2 AND `+alive, enabled, id)
	return err
}

func (s *Store) ToggleRuleEnabled(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `UPDATE rules SET enabled=NOT enabled, updated_at=now() WHERE id=$1 AND `+alive, id)
	return err
}

func (s *Store) UpdateRuleLastRun(ctx context.Context, id uint, t *time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE rules SET last_run_time=$1, updated_at=now() WHERE id=$2`, t, id)
	return err
}

func (s *Store) IncrementRunCount(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `UPDATE rules SET run_count=run_count+1 WHERE id=$1`, id)
	return err
}

func (s *Store) IncrementAlertCount(ctx context.Context, id uint, n int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE rules SET alert_count=alert_count+$1 WHERE id=$2`, n, id)
	return err
}

func (s *Store) CountRulesUsingChannel(ctx context.Context, channelID uint) (int64, error) {
	var n int64
	err := s.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM rule_channels rc JOIN rules r ON r.id = rc.rule_id
		WHERE rc.channel_id=$1 AND r.deleted_at IS NULL`, channelID)
	return n, err
}
