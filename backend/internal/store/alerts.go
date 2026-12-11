// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package store

import (
	"context"
	"fmt"
	"time"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/retain"
	"github.com/kevin197011/kkelk/internal/models"
)

func (s *Store) CreateAlert(ctx context.Context, a *models.Alert) error {
	a.CreatedAt = time.Now()
	return s.db.QueryRowxContext(ctx, `
		INSERT INTO alerts (created_at, rule_id, index_name, log_count, logs, time_range, status, error_msg)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		a.CreatedAt, a.RuleID, a.IndexName, a.LogCount, a.Logs, a.TimeRange, a.Status, a.ErrorMsg,
	).Scan(&a.ID)
}

func (s *Store) ListAlerts(ctx context.Context, page, pageSize int) ([]models.Alert, int64, error) {
	var total int64
	if err := s.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM alerts WHERE `+alive); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	var list []models.Alert
	if err := s.db.SelectContext(ctx, &list, `
		SELECT id, created_at, deleted_at, rule_id, index_name, log_count, time_range, status, error_msg
		FROM alerts WHERE `+alive+` ORDER BY created_at DESC LIMIT $1 OFFSET $2`, pageSize, offset); err != nil {
		return nil, 0, err
	}
	for i := range list {
		if r, err := s.GetRule(ctx, list[i].RuleID); err == nil {
			list[i].Rule = *r
		}
	}
	return list, total, nil
}

func (s *Store) GetAlert(ctx context.Context, id uint) (*models.Alert, error) {
	var a models.Alert
	err := s.db.GetContext(ctx, &a, `SELECT * FROM alerts WHERE id=$1 AND `+alive, id)
	if isNoRows(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if r, err := s.GetRule(ctx, a.RuleID); err == nil {
		a.Rule = *r
	}
	if len(a.Logs) > 10 {
		a.Logs = a.Logs[:10]
	}
	return &a, nil
}

func (s *Store) DeleteAlert(ctx context.Context, id uint) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM alerts WHERE id=$1`, id)
	return err
}

func (s *Store) BatchDeleteAlerts(ctx context.Context, ids []uint) error {
	for _, id := range ids {
		if err := s.DeleteAlert(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CleanupOldAlerts(ctx context.Context, olderThan time.Duration) (int64, error) {
	return retain.Older(ctx, s.db, retain.Spec{
		Table: "alerts", Column: "created_at", Before: time.Now().Add(-olderThan),
	})
}

func (s *Store) AlertStats(ctx context.Context, since time.Time) (total, sent, failed int64, err error) {
	err = s.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM alerts WHERE created_at>=$1 AND `+alive, since)
	if err != nil {
		return
	}
	err = s.db.GetContext(ctx, &sent, `SELECT COUNT(*) FROM alerts WHERE created_at>=$1 AND status='sent' AND `+alive, since)
	if err != nil {
		return
	}
	err = s.db.GetContext(ctx, &failed, `SELECT COUNT(*) FROM alerts WHERE created_at>=$1 AND status='failed' AND `+alive, since)
	return
}

type RuleAlertStats struct {
	RuleID    uint       `db:"rule_id" json:"rule_id"`
	RuleName  string     `db:"rule_name" json:"rule_name"`
	Total     int64      `db:"total" json:"total"`
	Sent      int64      `db:"sent" json:"sent"`
	Failed    int64      `db:"failed" json:"failed"`
	LastAlert *time.Time `db:"last_alert" json:"last_alert"`
}

func (s *Store) RuleAlertStats(ctx context.Context, since time.Time) ([]RuleAlertStats, error) {
	var list []RuleAlertStats
	err := s.db.SelectContext(ctx, &list, `
		SELECT alerts.rule_id, COALESCE(rules.name,'') AS rule_name,
			COUNT(*) AS total,
			SUM(CASE WHEN alerts.status='sent' THEN 1 ELSE 0 END) AS sent,
			SUM(CASE WHEN alerts.status='failed' THEN 1 ELSE 0 END) AS failed,
			MAX(alerts.created_at) AS last_alert
		FROM alerts LEFT JOIN rules ON rules.id=alerts.rule_id
		WHERE alerts.created_at>=$1 AND alerts.deleted_at IS NULL
		GROUP BY alerts.rule_id, rules.name ORDER BY total DESC`, since)
	return list, err
}

type TimeSeriesDataPoint struct {
	Time  string `json:"time"`
	Value int64  `json:"value"`
}

type RuleTimeSeriesStats struct {
	RuleID     uint                  `json:"rule_id"`
	RuleName   string                `json:"rule_name"`
	Total      int64                 `json:"total"`
	DataPoints []TimeSeriesDataPoint `json:"data_points"`
}

func calculateBucketInterval(ruleIntervalSeconds int) int {
	m := ruleIntervalSeconds / 60
	if m < 1 {
		m = 1
	}
	b := m * 5
	if b <= 5 {
		return 5
	}
	if b <= 15 {
		return 15
	}
	if b <= 30 {
		return 30
	}
	return 60
}

func (s *Store) RuleTimeSeriesStats(ctx context.Context, duration time.Duration) ([]RuleTimeSeriesStats, error) {
	utcNow := time.Now().UTC()
	since := utcNow.Add(-duration)
	rules, err := s.ListEnabledRules(ctx)
	if err != nil {
		return nil, err
	}
	type countRow struct {
		RuleID uint  `db:"rule_id"`
		Total  int64 `db:"total"`
	}
	var counts []countRow
	_ = s.db.SelectContext(ctx, &counts, `SELECT rule_id, COUNT(*) AS total FROM alerts WHERE created_at>=$1 AND `+alive+` GROUP BY rule_id`, since)
	countMap := map[uint]int64{}
	for _, c := range counts {
		countMap[c.RuleID] = c.Total
	}
	localTZ := time.UTC
	out := make([]RuleTimeSeriesStats, len(rules))
	for i, rule := range rules {
		bucketMin := calculateBucketInterval(rule.Interval)
		numBuckets := int(duration.Minutes()) / bucketMin
		if numBuckets > 48 {
			numBuckets = 48
		}
		if numBuckets < 6 {
			numBuckets = 6
		}
		intervalSeconds := bucketMin * 60
		alignedSinceUnix := (since.Unix() / int64(intervalSeconds)) * int64(intervalSeconds)
		alignedSince := time.Unix(alignedSinceUnix, 0).UTC()
		bucketDuration := time.Duration(bucketMin) * time.Minute
		points := make([]TimeSeriesDataPoint, numBuckets)
		for j := 0; j < numBuckets; j++ {
			label := utcNow.Add(-time.Duration(numBuckets-1-j) * bucketDuration)
			if label.Before(since) {
				label = since
			}
			points[j] = TimeSeriesDataPoint{Time: label.In(localTZ).Format("15:04")}
		}
		type bucket struct {
			Idx   int   `db:"bucket_index"`
			Count int64 `db:"count"`
		}
		var buckets []bucket
		q := fmt.Sprintf(`SELECT CAST((EXTRACT(EPOCH FROM created_at)::bigint - %d) / %d AS INTEGER) AS bucket_index, COUNT(*) AS count
			FROM alerts WHERE rule_id=$1 AND created_at>=$2 AND created_at<=$3 AND deleted_at IS NULL GROUP BY bucket_index`,
			alignedSince.Unix(), intervalSeconds)
		if err := s.db.SelectContext(ctx, &buckets, q, rule.ID, since, utcNow); err != nil {
			return nil, err
		}
		for _, b := range buckets {
			dbTime := alignedSince.Add(time.Duration(b.Idx) * bucketDuration)
			idx := numBuckets - 1 - int(utcNow.Sub(dbTime)/bucketDuration)
			if idx >= 0 && idx < numBuckets {
				points[idx].Value = b.Count
			}
		}
		out[i] = RuleTimeSeriesStats{RuleID: rule.ID, RuleName: rule.Name, Total: countMap[rule.ID], DataPoints: points}
	}
	return out, nil
}
