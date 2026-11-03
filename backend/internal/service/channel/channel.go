// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package channel

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	appconfig "github.com/kk/elk-helper/backend/internal/config"
	"github.com/kk/elk-helper/backend/internal/models"
	"github.com/kk/elk-helper/backend/internal/repository/database"
	"github.com/kk/elk-helper/backend/internal/security"
)

// Service provides notification channel management.
type Service struct{}

// NewService creates a channel service.
func NewService() *Service {
	return &Service{}
}

func validateChannel(ch *models.Channel) error {
	ch.Name = strings.TrimSpace(ch.Name)
	ch.Type = strings.TrimSpace(strings.ToLower(ch.Type))
	if ch.Name == "" {
		return fmt.Errorf("name is required")
	}
	if ch.Type == "" {
		ch.Type = models.ChannelTypeLark
	}
	if !models.IsValidChannelType(ch.Type) {
		return fmt.Errorf("invalid channel type: %s", ch.Type)
	}
	ch.WebhookURL = strings.TrimSpace(ch.WebhookURL)
	if ch.WebhookURL == "" {
		return fmt.Errorf("webhook_url is required")
	}
	u, err := url.Parse(ch.WebhookURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid webhook_url")
	}
	return nil
}

func decryptChannel(ch *models.Channel) error {
	if ch.WebhookURL == "" {
		return nil
	}
	plain, err := security.MaybeDecrypt(ch.WebhookURL, appconfig.AppConfig.Security.EncryptionKey)
	if err != nil {
		return fmt.Errorf("failed to decrypt webhook url: %w", err)
	}
	ch.WebhookURL = plain
	return nil
}

func encryptWebhook(raw string) (string, error) {
	return security.MaybeEncrypt(raw, appconfig.AppConfig.Security.EncryptionKey)
}

func attachUsageCounts(channels []models.Channel) error {
	if len(channels) == 0 {
		return nil
	}
	ids := make([]uint, len(channels))
	for i := range channels {
		ids[i] = channels[i].ID
	}
	type row struct {
		ChannelID uint
		Cnt       int64
	}
	var rows []row
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if err := db.Table("rule_channels").
		Select("channel_id as channel_id, count(*) as cnt").
		Where("channel_id IN ?", ids).
		Group("channel_id").
		Scan(&rows).Error; err != nil {
		return fmt.Errorf("failed to count channel usage: %w", err)
	}
	byID := map[uint]int64{}
	for _, r := range rows {
		byID[r.ChannelID] = r.Cnt
	}
	for i := range channels {
		channels[i].UsageCount = byID[channels[i].ID]
	}
	return nil
}

// GetAll returns all channels with usage counts.
func (s *Service) GetAll() ([]models.Channel, error) {
	var channels []models.Channel
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if err := db.Order("id ASC").Find(&channels).Error; err != nil {
		return nil, fmt.Errorf("failed to get channels: %w", err)
	}
	for i := range channels {
		if err := decryptChannel(&channels[i]); err != nil {
			return nil, err
		}
	}
	if err := attachUsageCounts(channels); err != nil {
		return nil, err
	}
	return channels, nil
}

// GetByID returns a channel by ID.
func (s *Service) GetByID(id uint) (*models.Channel, error) {
	var ch models.Channel
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if err := db.First(&ch, id).Error; err != nil {
		return nil, fmt.Errorf("channel not found: %w", err)
	}
	if err := decryptChannel(&ch); err != nil {
		return nil, err
	}
	return &ch, nil
}

// GetByName returns a channel by name.
func (s *Service) GetByName(name string) (*models.Channel, error) {
	var ch models.Channel
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if err := db.Where("name = ?", name).First(&ch).Error; err != nil {
		return nil, fmt.Errorf("channel not found: %w", err)
	}
	if err := decryptChannel(&ch); err != nil {
		return nil, err
	}
	return &ch, nil
}

// GetByIDs returns channels for the given IDs.
func (s *Service) GetByIDs(ids []uint) ([]models.Channel, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var channels []models.Channel
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if err := db.Where("id IN ?", ids).Find(&channels).Error; err != nil {
		return nil, fmt.Errorf("failed to get channels: %w", err)
	}
	for i := range channels {
		if err := decryptChannel(&channels[i]); err != nil {
			return nil, err
		}
	}
	return channels, nil
}

// Create creates a channel.
func (s *Service) Create(ch *models.Channel) error {
	if err := validateChannel(ch); err != nil {
		return err
	}
	enc, err := encryptWebhook(ch.WebhookURL)
	if err != nil {
		return fmt.Errorf("failed to encrypt webhook url: %w", err)
	}
	ch.WebhookURL = enc

	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if ch.IsDefault {
		if err := db.Model(&models.Channel{}).Where("is_default = ?", true).Update("is_default", false).Error; err != nil {
			return fmt.Errorf("failed to unset other defaults: %w", err)
		}
	}
	if err := db.Create(ch).Error; err != nil {
		return fmt.Errorf("failed to create channel: %w", err)
	}
	_ = decryptChannel(ch)
	return nil
}

// Update updates a channel.
func (s *Service) Update(id uint, ch *models.Channel) error {
	if err := validateChannel(ch); err != nil {
		return err
	}
	enc, err := encryptWebhook(ch.WebhookURL)
	if err != nil {
		return fmt.Errorf("failed to encrypt webhook url: %w", err)
	}
	ch.WebhookURL = enc

	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if ch.IsDefault {
		if err := db.Model(&models.Channel{}).Where("is_default = ? AND id != ?", true, id).Update("is_default", false).Error; err != nil {
			return fmt.Errorf("failed to unset other defaults: %w", err)
		}
	}
	updates := map[string]interface{}{
		"name":        ch.Name,
		"type":        ch.Type,
		"webhook_url": ch.WebhookURL,
		"is_default":  ch.IsDefault,
		"description": ch.Description,
		"enabled":     ch.Enabled,
	}
	if err := db.Model(&models.Channel{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update channel: %w", err)
	}
	return nil
}

// Delete deletes a channel if unused.
func (s *Service) Delete(id uint) error {
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	var count int64
	if err := db.Table("rule_channels").Where("channel_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check rule usage: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("cannot delete: %d rules are using this channel", count)
	}
	if err := db.Unscoped().Delete(&models.Channel{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete channel: %w", err)
	}
	return nil
}

// UpdateTestResult stores the last test outcome.
func (s *Service) UpdateTestResult(id uint, status string, errMsg string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"last_test_at": &now,
		"test_status":  status,
		"test_error":   errMsg,
	}
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if err := db.Model(&models.Channel{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update test result: %w", err)
	}
	return nil
}

// SetDefault marks a channel as default.
func (s *Service) SetDefault(id uint) error {
	db, cancel := database.WithTimeout(context.Background())
	defer cancel()
	if err := db.Model(&models.Channel{}).Where("is_default = ?", true).Update("is_default", false).Error; err != nil {
		return fmt.Errorf("failed to unset other defaults: %w", err)
	}
	if err := db.Model(&models.Channel{}).Where("id = ?", id).Update("is_default", true).Error; err != nil {
		return fmt.Errorf("failed to set default: %w", err)
	}
	return nil
}
