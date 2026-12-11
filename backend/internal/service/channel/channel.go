// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package channel

import (
	"context"
	"fmt"
	"strings"

	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/security"
	"github.com/kevin197011/kkelk/internal/store"
	"github.com/kevin197011/kkelk/internal/worker/notifier"
)

type Service struct {
	Store *store.Store
}

func NewService(st *store.Store) *Service { return &Service{Store: st} }

// Decrypt restores the plain webhook and reports the effective type:
// rows migrated from lark_configs say "lark" even when the URL is Teams.
func Decrypt(c *models.Channel) error {
	plain, err := security.MaybeDecrypt(c.WebhookURL, config.EncKey())
	if err != nil {
		return fmt.Errorf("failed to decrypt webhook url: %w", err)
	}
	c.WebhookURL = plain
	if notifier.IsTeamsWebhook(plain) {
		c.Type = models.ChannelTeams
	}
	return nil
}

func (s *Service) GetAll() ([]models.Channel, error) {
	list, err := s.Store.ListChannels(context.Background())
	if err != nil {
		return nil, err
	}
	for i := range list {
		if err := Decrypt(&list[i]); err != nil {
			return nil, err
		}
	}
	return list, nil
}

func (s *Service) GetByID(id uint) (*models.Channel, error) {
	c, err := s.Store.GetChannel(context.Background(), id)
	if err != nil {
		return nil, fmt.Errorf("channel not found: %w", err)
	}
	if err := Decrypt(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Create(c *models.Channel) error {
	if err := prepare(c); err != nil {
		return err
	}
	if c.IsDefault {
		_ = s.Store.UnsetDefaultChannel(context.Background(), 0)
	}
	if err := s.Store.CreateChannel(context.Background(), c); err != nil {
		return err
	}
	return Decrypt(c)
}

func (s *Service) Update(id uint, c *models.Channel) error {
	if err := prepare(c); err != nil {
		return err
	}
	if c.IsDefault {
		_ = s.Store.UnsetDefaultChannel(context.Background(), id)
	}
	return s.Store.UpdateChannel(context.Background(), id, c)
}

func (s *Service) Delete(id uint) error {
	n, err := s.Store.CountRulesUsingChannel(context.Background(), id)
	if err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("cannot delete: %d rules are using this channel", n)
	}
	return s.Store.DeleteChannel(context.Background(), id)
}

func (s *Service) UpdateTestResult(id uint, status, errMsg string) error {
	return s.Store.UpdateChannelTest(context.Background(), id, status, errMsg)
}

func (s *Service) SetDefault(id uint) error {
	return s.Store.SetDefaultChannel(context.Background(), id)
}

// prepare validates type and URL, then encrypts the webhook for storage.
func prepare(c *models.Channel) error {
	c.Type = strings.ToLower(strings.TrimSpace(c.Type))
	switch c.Type {
	case "":
		c.Type = models.ChannelLark
		if notifier.IsTeamsWebhook(c.WebhookURL) {
			c.Type = models.ChannelTeams
		}
	case models.ChannelLark, models.ChannelTeams:
	default:
		return fmt.Errorf("unsupported channel type %q (want lark or teams)", c.Type)
	}
	if err := notifier.CheckWebhookURL(c.WebhookURL); err != nil {
		return err
	}
	enc, err := security.MaybeEncrypt(c.WebhookURL, config.EncKey())
	if err != nil {
		return err
	}
	c.WebhookURL = enc
	return nil
}
