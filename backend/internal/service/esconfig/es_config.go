// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package es_config

import (
	"context"
	"fmt"

	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/security"
	"github.com/kevin197011/kkelk/internal/store"
)

type Service struct {
	Store *store.Store
}

func NewService(st *store.Store) *Service { return &Service{Store: st} }

func decryptES(c *models.ESConfig) error {
	if c.Password == "" {
		return nil
	}
	plain, err := security.MaybeDecrypt(c.Password, config.EncKey())
	if err != nil {
		return fmt.Errorf("failed to decrypt ES config password: %w", err)
	}
	c.Password = plain
	return nil
}

func (s *Service) GetAll() ([]models.ESConfig, error) {
	list, err := s.Store.ListESConfigs(context.Background())
	if err != nil {
		return nil, err
	}
	for i := range list {
		if err := decryptES(&list[i]); err != nil {
			return nil, err
		}
	}
	return list, nil
}

func (s *Service) GetByID(id uint) (*models.ESConfig, error) {
	c, err := s.Store.GetESConfig(context.Background(), id)
	if err != nil {
		return nil, fmt.Errorf("ES config not found: %w", err)
	}
	if err := decryptES(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetDefault() (*models.ESConfig, error) {
	c, err := s.Store.GetDefaultESConfig(context.Background())
	if err != nil {
		return nil, fmt.Errorf("no ES config found: %w", err)
	}
	if err := decryptES(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) GetByName(name string) (*models.ESConfig, error) {
	c, err := s.Store.GetESConfigByName(context.Background(), name)
	if err != nil {
		return nil, fmt.Errorf("ES config not found: %w", err)
	}
	if err := decryptES(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Service) Create(c *models.ESConfig) error {
	if _, err := s.Store.GetESConfigByName(context.Background(), c.Name); err == nil {
		return fmt.Errorf("configuration name already exists")
	}
	if c.IsDefault {
		_ = s.Store.UnsetDefaultES(context.Background(), 0)
	}
	if c.Password != "" {
		enc, err := security.MaybeEncrypt(c.Password, config.EncKey())
		if err != nil {
			return err
		}
		c.Password = enc
	}
	if err := s.Store.CreateESConfig(context.Background(), c); err != nil {
		return err
	}
	_ = decryptES(c)
	return nil
}

func (s *Service) Update(id uint, c *models.ESConfig) error {
	if c.IsDefault {
		_ = s.Store.UnsetDefaultES(context.Background(), id)
	}
	fields := map[string]any{
		"name": c.Name, "url": c.URL, "username": c.Username, "use_ssl": c.UseSSL,
		"skip_verify": c.SkipVerify, "is_default": c.IsDefault, "description": c.Description, "enabled": c.Enabled,
	}
	if c.Password != "" {
		enc, err := security.MaybeEncrypt(c.Password, config.EncKey())
		if err != nil {
			return err
		}
		fields["password"] = enc
	}
	if c.CACertificate != "" {
		fields["ca_certificate"] = c.CACertificate
	}
	return s.Store.UpdateESConfig(context.Background(), id, fields)
}

func (s *Service) Delete(id uint) error {
	return s.Store.DeleteESConfig(context.Background(), id)
}

func (s *Service) UpdateTestResult(id uint, status, errMsg string) error {
	return s.Store.UpdateESTest(context.Background(), id, status, errMsg)
}

func (s *Service) SetDefault(id uint) error {
	return s.Store.SetDefaultES(context.Background(), id)
}
