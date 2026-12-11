// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package rule

import (
	"context"
	"fmt"
	"time"

	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/security"
	"github.com/kevin197011/kkelk/internal/service/channel"
	"github.com/kevin197011/kkelk/internal/store"
	"github.com/kevin197011/kkelk/internal/worker/notifier"
)

type Service struct {
	Store *store.Store
}

func NewService(st *store.Store) *Service { return &Service{Store: st} }

func (s *Service) GetAll() ([]models.Rule, error) {
	rules, err := s.Store.ListRules(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get rules: %w", err)
	}
	if err := decryptRuleSecrets(rules); err != nil {
		return nil, err
	}
	return rules, nil
}

func (s *Service) GetAllPaged(page, pageSize int) ([]models.Rule, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	rules, total, err := s.Store.ListRulesPaged(context.Background(), page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get rules: %w", err)
	}
	if err := decryptRuleSecrets(rules); err != nil {
		return nil, 0, err
	}
	return rules, total, nil
}

func (s *Service) GetByID(id uint) (*models.Rule, error) {
	rule, err := s.Store.GetRule(context.Background(), id)
	if err != nil {
		return nil, fmt.Errorf("rule not found: %w", err)
	}
	if err := decryptRuleSecretInPlace(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *Service) GetByName(name string) (*models.Rule, error) {
	rule, err := s.Store.GetRuleByName(context.Background(), name)
	if err != nil {
		return nil, fmt.Errorf("rule not found: %w", err)
	}
	if err := decryptRuleSecretInPlace(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *Service) Create(rule *models.Rule) error {
	normalizeChannelIDs(rule)
	if rule.LarkWebhook != "" {
		if err := notifier.CheckWebhookURL(rule.LarkWebhook); err != nil {
			return err
		}
		enc, err := security.MaybeEncrypt(rule.LarkWebhook, config.EncKey())
		if err != nil {
			return fmt.Errorf("failed to encrypt rule webhook: %w", err)
		}
		rule.LarkWebhook = enc
	}
	if err := s.Store.CreateRule(context.Background(), rule); err != nil {
		return fmt.Errorf("failed to create rule: %w", err)
	}
	_ = decryptRuleSecretInPlace(rule)
	return nil
}

func (s *Service) Update(id uint, rule *models.Rule) error {
	normalizeChannelIDs(rule)
	if rule.LarkWebhook != "" {
		if err := notifier.CheckWebhookURL(rule.LarkWebhook); err != nil {
			return err
		}
		enc, err := security.MaybeEncrypt(rule.LarkWebhook, config.EncKey())
		if err != nil {
			return fmt.Errorf("failed to encrypt rule webhook: %w", err)
		}
		rule.LarkWebhook = enc
	}
	if err := s.Store.UpdateRule(context.Background(), id, rule); err != nil {
		return fmt.Errorf("failed to update rule: %w", err)
	}
	return nil
}

func (s *Service) Delete(id uint) error {
	return s.Store.DeleteRule(context.Background(), id)
}

func (s *Service) GetEnabled() ([]models.Rule, error) {
	rules, err := s.Store.ListEnabledRules(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get enabled rules: %w", err)
	}
	if err := decryptRuleSecrets(rules); err != nil {
		return nil, err
	}
	return rules, nil
}

func (s *Service) UpdateLastRunTime(id uint, lastRunTime *time.Time) error {
	return s.Store.UpdateRuleLastRun(context.Background(), id, lastRunTime)
}

func (s *Service) EnableRule(id uint) error {
	return s.Store.SetRuleEnabled(context.Background(), id, true)
}

func (s *Service) DisableRule(id uint) error {
	return s.Store.SetRuleEnabled(context.Background(), id, false)
}

func (s *Service) ToggleEnabled(id uint) error {
	return s.Store.ToggleRuleEnabled(context.Background(), id)
}

func (s *Service) IncrementRunCount(id uint) error {
	return s.Store.IncrementRunCount(context.Background(), id)
}

func (s *Service) IncrementAlertCount(id uint, count int64) error {
	return s.Store.IncrementAlertCount(context.Background(), id, count)
}

func (s *Service) Clone(id uint, newName string) (*models.Rule, error) {
	original, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}
	cloned := models.Rule{
		Name: newName, IndexPattern: original.IndexPattern, Queries: original.Queries,
		Enabled: original.Enabled, Interval: original.Interval, ESConfigID: original.ESConfigID,
		LarkWebhook: original.LarkWebhook, ChannelIDs: original.ChannelIDs, Description: original.Description,
	}
	if err := s.Create(&cloned); err != nil {
		return nil, err
	}
	return s.GetByID(cloned.ID)
}

func decryptRuleSecrets(rules []models.Rule) error {
	for i := range rules {
		if err := decryptRuleSecretInPlace(&rules[i]); err != nil {
			return err
		}
	}
	return nil
}

func decryptRuleSecretInPlace(rule *models.Rule) error {
	if rule.LarkWebhook != "" {
		plain, err := security.MaybeDecrypt(rule.LarkWebhook, config.EncKey())
		if err != nil {
			return fmt.Errorf("failed to decrypt rule webhook: %w", err)
		}
		rule.LarkWebhook = plain
	}
	for i := range rule.Channels {
		if err := channel.Decrypt(&rule.Channels[i]); err != nil {
			return err
		}
	}
	if rule.ESConfig != nil && rule.ESConfig.Password != "" {
		plain, err := security.MaybeDecrypt(rule.ESConfig.Password, config.EncKey())
		if err != nil {
			return fmt.Errorf("failed to decrypt es config password: %w", err)
		}
		rule.ESConfig.Password = plain
	}
	return nil
}

// normalizeChannelIDs folds the legacy single lark_config_id into channel_ids and drops duplicates.
func normalizeChannelIDs(rule *models.Rule) {
	ids := rule.ChannelIDs
	if rule.LegacyLarkConfigID != nil {
		ids = append(ids, *rule.LegacyLarkConfigID)
		rule.LegacyLarkConfigID = nil
	}
	seen := make(map[uint]bool, len(ids))
	unique := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id != 0 && !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	rule.ChannelIDs = unique
}
