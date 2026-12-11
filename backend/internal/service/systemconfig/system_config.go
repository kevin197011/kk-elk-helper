// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package system_config

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/store"
)

type Service struct {
	Store *store.Store
}

func NewService(st *store.Store) *Service { return &Service{Store: st} }

func (s *Service) GetCleanupConfig() (*models.CleanupConfig, error) {
	row, err := s.Store.GetSystemConfig(context.Background(), "cleanup_config")
	if err == store.ErrNotFound {
		return &models.CleanupConfig{Enabled: true, Hour: 3, Minute: 0, RetentionDays: 90, LastExecutionStatus: "never"}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg models.CleanupConfig
	if err := json.Unmarshal([]byte(row.Value), &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse cleanup config: %w", err)
	}
	if cfg.LastExecutionStatus == "" {
		cfg.LastExecutionStatus = "never"
	}
	return &cfg, nil
}

func (s *Service) UpdateCleanupConfig(cfg *models.CleanupConfig) error {
	if cfg.Hour < 0 || cfg.Hour > 23 {
		return fmt.Errorf("hour must be between 0 and 23")
	}
	if cfg.Minute < 0 || cfg.Minute > 59 {
		return fmt.Errorf("minute must be between 0 and 59")
	}
	if cfg.RetentionDays < 1 {
		return fmt.Errorf("retention_days must be at least 1")
	}
	existing, err := s.GetCleanupConfig()
	if err != nil {
		return err
	}
	if existing != nil {
		if cfg.LastExecutionStatus == "" {
			cfg.LastExecutionStatus = existing.LastExecutionStatus
		}
		if cfg.LastExecutionTime == nil {
			cfg.LastExecutionTime = existing.LastExecutionTime
		}
		if cfg.LastExecutionResult == "" {
			cfg.LastExecutionResult = existing.LastExecutionResult
		}
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.Store.UpsertSystemConfig(context.Background(), "cleanup_config", string(b), "定时清理任务配置：执行时间、保留天数")
}

func (s *Service) UpdateCleanupExecutionStatus(status, result string) error {
	cfg, err := s.GetCleanupConfig()
	if err != nil {
		return err
	}
	now := time.Now()
	cfg.LastExecutionStatus = status
	cfg.LastExecutionTime = &now
	cfg.LastExecutionResult = result
	return s.UpdateCleanupConfig(cfg)
}
