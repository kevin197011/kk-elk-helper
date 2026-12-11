// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package alert

import (
	"context"
	"time"

	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/store"
)

type Service struct {
	Store *store.Store
}

func NewService(st *store.Store) *Service { return &Service{Store: st} }

func (s *Service) Create(a *models.Alert) error {
	return s.Store.CreateAlert(context.Background(), a)
}

func (s *Service) GetAll(page, pageSize int) ([]models.Alert, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return s.Store.ListAlerts(context.Background(), page, pageSize)
}

func (s *Service) GetByID(id uint) (*models.Alert, error) {
	return s.Store.GetAlert(context.Background(), id)
}

func (s *Service) Delete(id uint) error {
	return s.Store.DeleteAlert(context.Background(), id)
}

func (s *Service) GetStats(duration time.Duration) (map[string]interface{}, error) {
	total, sent, failed, err := s.Store.AlertStats(context.Background(), time.Now().Add(-duration))
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"total": total, "sent": sent, "failed": failed}, nil
}

func (s *Service) BatchDelete(ids []uint) error {
	return s.Store.BatchDeleteAlerts(context.Background(), ids)
}

func (s *Service) CleanupOldData(olderThan time.Duration) (int64, error) {
	return s.Store.CleanupOldAlerts(context.Background(), olderThan)
}

type RuleAlertStats = store.RuleAlertStats
type TimeSeriesDataPoint = store.TimeSeriesDataPoint
type RuleTimeSeriesStats = store.RuleTimeSeriesStats

func (s *Service) GetRuleAlertStats(duration time.Duration) ([]RuleAlertStats, error) {
	return s.Store.RuleAlertStats(context.Background(), time.Now().Add(-duration))
}

func (s *Service) GetRuleTimeSeriesStats(duration time.Duration, _ int) ([]RuleTimeSeriesStats, error) {
	return s.Store.RuleTimeSeriesStats(context.Background(), duration)
}

func (s *Service) GetByRuleID(ruleID uint, limit int) ([]models.Alert, error) {
	list, _, err := s.Store.ListAlerts(context.Background(), 1, 200)
	if err != nil {
		return nil, err
	}
	var out []models.Alert
	for _, a := range list {
		if a.RuleID == ruleID {
			out = append(out, a)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}
