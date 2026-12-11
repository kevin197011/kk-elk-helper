// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package executor

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/service/alert"
	es_config "github.com/kevin197011/kkelk/internal/service/esconfig"
	"github.com/kevin197011/kkelk/internal/service/query"
	"github.com/kevin197011/kkelk/internal/service/rule"
	"github.com/kevin197011/kkelk/internal/worker/notifier"
)

// recordAttemptMarker updates last_run_time before ES when the rule has never succeeded.
// That timestamp is only used for retry throttling until run_count > 0; ES window still uses full interval lookback.
func (e *Executor) recordAttemptMarker(ruleModel *models.Rule, attemptAt time.Time) {
	if hasSuccessfulRun(ruleModel) {
		return
	}
	if err := e.ruleService.UpdateLastRunTime(ruleModel.ID, &attemptAt); err != nil {
		slog.Warn("Failed to record attempt marker", "rule_id", ruleModel.ID, "error", err)
		return
	}
	ruleModel.LastRunTime = &attemptAt
}

// Executor executes rule queries and sends alerts
type Executor struct {
	defaultQueryService *query.Service // Fallback service using environment variables
	esConfigService     *es_config.Service
	ruleService         *rule.Service
	alertService        *alert.Service
	batchSize           int
	retryTimes          int
}

// NewExecutor creates a new executor
func NewExecutor(defaultQueryService *query.Service, esConfigService *es_config.Service, ruleService *rule.Service, alertService *alert.Service, retryTimes, batchSize int) *Executor {
	return &Executor{
		defaultQueryService: defaultQueryService,
		esConfigService:     esConfigService,
		ruleService:         ruleService,
		alertService:        alertService,
		batchSize:           batchSize,
		retryTimes:          retryTimes,
	}
}

// ExecuteRule executes a single rule (with time interval check)
func (e *Executor) ExecuteRule(ctx context.Context, ruleModel *models.Rule) error {
	return e.ExecuteRuleWithOptions(ctx, ruleModel, false)
}

// ExecuteRuleForce executes a single rule immediately (skip time interval check)
func (e *Executor) ExecuteRuleForce(ctx context.Context, ruleModel *models.Rule) error {
	return e.ExecuteRuleWithOptions(ctx, ruleModel, true)
}

// ExecuteRuleWithOptions executes a single rule with options
// forceExecute: if true, skip the time interval check and execute immediately
func (e *Executor) ExecuteRuleWithOptions(ctx context.Context, ruleModel *models.Rule, forceExecute bool) error {
	slog.Info("ExecuteRule called", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name, "interval", ruleModel.Interval, "force_execute", forceExecute)

	currentTime := time.Now()
	requiredInterval := ruleIntervalDuration(ruleModel.Interval)

	if !shouldRunNow(ruleModel, currentTime, forceExecute) {
		anchor := ruleModel.LastRunTime
		var since time.Duration
		if anchor != nil {
			since = currentTime.Sub(*anchor)
		}
		slog.Info("Skipping execution - not enough time passed",
			"rule_id", ruleModel.ID,
			"run_count", ruleModel.RunCount,
			"time_since_anchor", since,
			"required_interval", requiredInterval,
			"has_successful_run", hasSuccessfulRun(ruleModel))
		return ErrSkippedInterval
	}

	lastRun := computeESWindowStart(ruleModel, currentTime)
	timeSinceAnchor := currentTime.Sub(lastRun)
	if hasSuccessfulRun(ruleModel) {
		slog.Info("Using last successful run for ES window",
			"rule_id", ruleModel.ID,
			"last_run", ruleModel.LastRunTime.Format("2006-01-02 15:04:05"),
			"es_from", lastRun.Format("2006-01-02 15:04:05"))
	} else if ruleModel.LastRunTime != nil {
		slog.Info("Retry after failed attempt (ES window uses full interval lookback)",
			"rule_id", ruleModel.ID,
			"last_attempt", ruleModel.LastRunTime.Format("2006-01-02 15:04:05"),
			"es_from", lastRun.Format("2006-01-02 15:04:05"),
			"lookback", requiredInterval)
	} else {
		slog.Info("First execution (no prior run)",
			"rule_id", ruleModel.ID,
			"es_from", lastRun.Format("2006-01-02 15:04:05"),
			"lookback", requiredInterval)
	}

	if forceExecute {
		slog.Info("Force executing rule (skip time check)", "rule_id", ruleModel.ID, "time_since_anchor", timeSinceAnchor, "required_interval", requiredInterval)
	} else {
		slog.Info("Proceeding with execution", "rule_id", ruleModel.ID, "time_since_anchor", timeSinceAnchor, "required_interval", requiredInterval)
	}

	e.recordAttemptMarker(ruleModel, currentTime)

	if !notifier.HasTarget(ruleModel) {
		slog.Error("No notification target configured", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name, "channels", len(ruleModel.Channels))
		return fmt.Errorf("no enabled channel or lark_webhook configured for rule %d", ruleModel.ID)
	}

	// Get query service based on rule's ES config
	queryService, err := e.getQueryService(ruleModel)
	if err != nil {
		return fmt.Errorf("failed to get query service: %w", err)
	}

	// Query logs using the adjusted lastRun time (with overlap to prevent data loss)
	// The overlap ensures we don't miss logs at the boundary
	slog.Info("Querying logs", "rule_id", ruleModel.ID, "index_pattern", ruleModel.IndexPattern, "from_time", lastRun.Format("2006-01-02 15:04:05"), "to_time", currentTime.Format("2006-01-02 15:04:05"))
	logs, err := queryService.QueryLogs(ctx, ruleModel, lastRun, currentTime, e.batchSize)
	if err != nil {
		slog.Error("Query failed", "rule_id", ruleModel.ID, "error", err)
		return fmt.Errorf("query failed: %w", err)
	}

	slog.Info("Query completed", "rule_id", ruleModel.ID, "logs_found", len(logs))

	// Update last run time immediately after successful query (synchronous to prevent data loss)
	// This ensures the next query starts from the correct time
	now := currentTime
	if err := e.ruleService.UpdateLastRunTime(ruleModel.ID, &now); err != nil {
		slog.Warn("Failed to update last run time", "rule_id", ruleModel.ID, "error", err)
		// Continue even if update fails, but log the error
	}

	if err := e.ruleService.IncrementRunCount(ruleModel.ID); err != nil {
		slog.Warn("Failed to increment run count", "rule_id", ruleModel.ID, "error", err)
	} else {
		ruleModel.RunCount++
	}

	if len(logs) == 0 {
		slog.Info("No logs matched, skipping alert", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name)
		return nil // No logs matched
	}

	// Send alert and create alert record in a separate goroutine
	timeRange := fmt.Sprintf("%s ~ %s", lastRun.Format("2006-01-02 15:04:05"), currentTime.Format("2006-01-02 15:04:05"))
	slog.Info("Found logs, triggering alert", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name, "log_count", len(logs), "time_range", timeRange)

	go e.sendAlertAsync(ruleModel, logs, lastRun, currentTime, timeRange)

	return nil
}

// sendAlertAsync sends alert asynchronously in a separate goroutine
func (e *Executor) sendAlertAsync(ruleModel *models.Rule, logs []map[string]interface{}, fromTime, toTime time.Time, timeRange string) {
	slog.Info("sendAlertAsync started", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name, "log_count", len(logs))

	originalLogCount := len(logs)
	logsForNotify := logs
	if len(logsForNotify) > 10 {
		// Alert notify only needs a few samples; keep the payload small.
		logsForNotify = logsForNotify[:10]
	}

	slog.Info("Sending alert notification", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name, "channels", len(ruleModel.Channels), "retry_times", e.retryTimes)

	sendTimeout := 20 * time.Second
	if config.Current != nil && config.Current.Worker.AlertTimeout > 0 {
		sendTimeout = time.Duration(config.Current.Worker.AlertTimeout) * time.Second
	}

	sendCtx, cancel := context.WithTimeout(context.Background(), sendTimeout)
	defer cancel()

	err := func() error {
		// Notifier HTTP client already times out; context is a second deadline.
		type result struct{ err error }
		ch := make(chan result, 1)
		go func() {
			ch <- result{err: notifier.Dispatch(ruleModel, logsForNotify, originalLogCount, fromTime, toTime, e.retryTimes)}
		}()

		select {
		case r := <-ch:
			return r.err
		case <-sendCtx.Done():
			return fmt.Errorf("alert send timeout after %s", sendTimeout)
		}
	}()

	if err != nil {
		slog.Error("Alert send failed", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name, "error", err)
	} else {
		slog.Info("Alert sent successfully", "rule_id", ruleModel.ID, "rule_name", ruleModel.Name)
	}

	// Determine alert status
	alertStatus := models.AlertStatusSent
	errorMsg := ""
	if err != nil {
		alertStatus = models.AlertStatusFailed
		errorMsg = err.Error()
	}

	// Persist only a capped sample of logs to prevent DB bloat.
	logsForStorage := logs
	if len(logsForStorage) > 50 {
		logsForStorage = logsForStorage[:50]
	}

	// Create alert record
	alertRecord := &models.Alert{
		RuleID:    ruleModel.ID,
		IndexName: ruleModel.IndexPattern,
		LogCount:  originalLogCount,
		Logs:      models.LogData(logsForStorage),
		TimeRange: timeRange,
		Status:    alertStatus,
		ErrorMsg:  errorMsg,
	}

	// Create alert record (async)
	if err := e.alertService.Create(alertRecord); err != nil {
		slog.Error("Failed to create alert record", "rule_id", ruleModel.ID, "error", err)
	} else {
		slog.Info("Alert record created", "rule_id", ruleModel.ID, "alert_status", alertStatus, "log_count", len(logs))
	}

	// Update alert count if successful (async)
	// Increment by 1 per alert record (execution count), not by log count
	if err == nil {
		go func() {
			if err := e.ruleService.IncrementAlertCount(ruleModel.ID, 1); err != nil {
				slog.Warn("Failed to increment alert count", "rule_id", ruleModel.ID, "error", err)
			}
		}()
	}
}

// getQueryService returns a query service based on rule's ES config
func (e *Executor) getQueryService(ruleModel *models.Rule) (*query.Service, error) {
	// If rule has ES config, use it
	if ruleModel.ESConfigID != nil && ruleModel.ESConfig != nil {
		if !ruleModel.ESConfig.Enabled {
			return nil, fmt.Errorf("ES config is disabled")
		}
		return query.NewServiceFromConfig(ruleModel.ESConfig)
	}

	// If rule has ES config ID but ESConfig is not loaded, fetch it
	if ruleModel.ESConfigID != nil {
		esConfig, err := e.esConfigService.GetByID(*ruleModel.ESConfigID)
		if err != nil {
			return nil, fmt.Errorf("failed to get ES config: %w", err)
		}
		if !esConfig.Enabled {
			return nil, fmt.Errorf("ES config is disabled")
		}
		return query.NewServiceFromConfig(esConfig)
	}

	// Fallback to default query service (using environment variables)
	if e.defaultQueryService == nil {
		return nil, fmt.Errorf("no query service available")
	}
	return e.defaultQueryService, nil
}
