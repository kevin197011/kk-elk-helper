// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/traceid"
	"github.com/kevin197011/kkelk/internal/models"
	"github.com/kevin197011/kkelk/internal/service/auth"
	"github.com/kevin197011/kkelk/internal/service/query"
	"github.com/kevin197011/kkelk/internal/worker/notifier"
	"github.com/kevin197011/kkelk/internal/worker/scheduler"
)

func (s *Server) listRules(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("page") == "" && q.Get("page_size") == "" {
		list, err := s.Rules.GetAll()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeItems(w, list)
		return
	}
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("page_size"))
	list, total, err := s.Rules.GetAllPaged(page, size)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	writeList(w, list, int(total), page, size)
}

func (s *Server) getRule(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid rule ID")
		return
	}
	rule, err := s.Rules.GetByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeOK(w, rule)
}

func (s *Server) createRule(w http.ResponseWriter, r *http.Request) {
	var rule models.Rule
	if err := decodeJSON(r, &rule); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.Rules.Create(&rule); err != nil {
		writeStoreErr(w, err)
		return
	}
	if rule.Enabled {
		if sched := scheduler.GetGlobalScheduler(); sched != nil {
			sched.TriggerRule(rule.ID)
		}
	}
	writeCreated(w, rule)
}

func (s *Server) updateRule(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid rule ID")
		return
	}
	var rule models.Rule
	if err := decodeJSON(r, &rule); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.Rules.Update(id, &rule); err != nil {
		writeStoreErr(w, err)
		return
	}
	updated, err := s.Rules.GetByID(id)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeOK(w, updated)
}

func (s *Server) deleteRule(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid rule ID")
		return
	}
	if err := s.Rules.Delete(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) toggleRule(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid rule ID")
		return
	}
	if err := s.Rules.ToggleEnabled(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	rule, err := s.Rules.GetByID(id)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if rule.Enabled {
		if sched := scheduler.GetGlobalScheduler(); sched != nil {
			sched.TriggerRule(id)
		}
	}
	writeOK(w, rule)
}

func (s *Server) cloneRule(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid rule ID")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil || req.Name == "" {
		writeErr(w, 400, "name is required")
		return
	}
	cloned, err := s.Rules.Clone(id, req.Name)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeCreated(w, cloned)
}

func (s *Server) testRule(w http.ResponseWriter, r *http.Request) {
	var rule models.Rule
	if err := decodeJSON(r, &rule); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	qs := s.Query
	if rule.ESConfigID != nil {
		es, err := s.ES.GetByID(*rule.ESConfigID)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": "ES config not found", "success": false})
			return
		}
		if !es.Enabled {
			writeJSON(w, 400, map[string]any{"error": "ES config is disabled", "success": false})
			return
		}
		qs, err = query.NewServiceFromConfig(es)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error(), "success": false})
			return
		}
	}
	if qs == nil {
		writeJSON(w, 400, map[string]any{"error": "Elasticsearch source not configured; pick an ES source in the rule first", "success": false})
		return
	}
	toTime := time.Now()
	fromTime := toTime.Add(-10 * time.Minute)
	logs, err := qs.QueryLogs(r.Context(), &rule, fromTime, toTime, 100)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error(), "success": false})
		return
	}
	writeJSON(w, 200, map[string]any{
		"success": true,
		"data": map[string]any{
			"count": len(logs), "logs": logs,
			"time_range": map[string]string{"from": fromTime.Format(time.RFC3339), "to": toTime.Format(time.RFC3339)},
		},
	})
}

func (s *Server) batchDeleteRules(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []uint `json:"ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	var errs []string
	ok := 0
	for _, id := range req.IDs {
		if err := s.Rules.Delete(id); err != nil {
			errs = append(errs, err.Error())
		} else {
			ok++
		}
	}
	writeJSON(w, 200, map[string]any{"success_count": ok, "error_count": len(errs), "errors": errs})
}

func (s *Server) exportRules(w http.ResponseWriter, _ *http.Request) {
	rules, err := s.Rules.GetAll()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	clean := make([]map[string]any, 0, len(rules))
	for _, rule := range rules {
		item := map[string]any{
			"name": rule.Name, "index_pattern": rule.IndexPattern, "queries": rule.Queries,
			"enabled": rule.Enabled, "interval": rule.Interval, "description": rule.Description,
		}
		if rule.ESConfigID != nil {
			item["es_config_id"] = *rule.ESConfigID
		}
		if len(rule.ChannelIDs) > 0 {
			item["channel_ids"] = rule.ChannelIDs
		}
		if rule.LarkWebhook != "" {
			item["lark_webhook"] = rule.LarkWebhook
		}
		clean = append(clean, item)
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=rules_export_%s.json", time.Now().Format("20060102_150405")))
	writeJSON(w, 200, map[string]any{"version": "1.0", "exported_at": time.Now().Format(time.RFC3339), "rules": clean})
}

func (s *Server) importRules(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rules []models.Rule `json:"rules"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	created, updated, skipped := 0, 0, 0
	var errs []string
	for i, rule := range req.Rules {
		rule.ID = 0
		if rule.Name == "" || rule.IndexPattern == "" {
			errs = append(errs, fmt.Sprintf("Rule #%d: name and index_pattern required", i+1))
			continue
		}
		if existing, err := s.Rules.GetByName(rule.Name); err == nil && existing != nil {
			if err := s.Rules.Update(existing.ID, &rule); err != nil {
				errs = append(errs, err.Error())
			} else {
				updated++
			}
			continue
		}
		if err := s.Rules.Create(&rule); err != nil {
			if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
				skipped++
				continue
			}
			errs = append(errs, err.Error())
			continue
		}
		created++
	}
	writeJSON(w, 200, map[string]any{
		"created_count": created, "updated_count": updated, "skipped_count": skipped,
		"error_count": len(errs), "errors": errs,
	})
}

func (s *Server) listAlerts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	list, total, err := s.Alerts.GetAll(page, size)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeList(w, list, int(total), page, size)
}

func (s *Server) getAlert(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid alert ID")
		return
	}
	a, err := s.Alerts.GetByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeOK(w, a)
}

func (s *Server) deleteAlert(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid alert ID")
		return
	}
	if err := s.Alerts.Delete(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) batchDeleteAlerts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []uint `json:"ids"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.Alerts.BatchDelete(req.IDs); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) alertStats(w http.ResponseWriter, r *http.Request) {
	hours, _ := strconv.Atoi(r.URL.Query().Get("hours"))
	if hours <= 0 {
		hours = 24
	}
	stats, err := s.Alerts.GetStats(time.Duration(hours) * time.Hour)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeOK(w, stats)
}

func (s *Server) ruleAlertStats(w http.ResponseWriter, _ *http.Request) {
	stats, err := s.Alerts.GetRuleAlertStats(24 * time.Hour)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeItems(w, stats)
}

func (s *Server) ruleTimeSeries(w http.ResponseWriter, _ *http.Request) {
	stats, err := s.Alerts.GetRuleTimeSeriesStats(24*time.Hour, 0)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeItems(w, stats)
}

func (s *Server) status(w http.ResponseWriter, _ *http.Request) {
	rules, err := s.Rules.GetAll()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	enabled := 0
	for _, r := range rules {
		if r.Enabled {
			enabled++
		}
	}
	stats, _ := s.Alerts.GetStats(24 * time.Hour)
	writeOK(w, map[string]any{
		"rules":         map[string]any{"total": len(rules), "enabled": enabled},
		"elasticsearch": s.esStatus(),
		"alerts_24h":    stats,
	})
}

func (s *Server) esStatus() map[string]any {
	configs, err := s.ES.GetAll()
	if err != nil {
		return map[string]any{"status": "unknown", "total": 0}
	}
	success, failed, unknown := 0, 0, 0
	var details []map[string]any
	n := 0
	for _, c := range configs {
		if !c.Enabled {
			continue
		}
		n++
		st := c.TestStatus
		switch st {
		case "success":
			success++
		case "failed":
			failed++
		default:
			unknown++
			st = "unknown"
		}
		details = append(details, map[string]any{"id": c.ID, "name": c.Name, "url": c.URL, "status": st})
	}
	overall := "unknown"
	if success > 0 {
		overall = "connected"
	} else if failed > 0 {
		overall = "disconnected"
	}
	if n == 0 {
		overall = "not_configured"
	}
	return map[string]any{"status": overall, "total": n, "success_count": success, "failed_count": failed, "unknown_count": unknown, "details": details}
}

func (s *Server) listES(w http.ResponseWriter, _ *http.Request) {
	list, err := s.ES.GetAll()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeItems(w, list)
}

func (s *Server) getES(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid config ID")
		return
	}
	c, err := s.ES.GetByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeOK(w, c)
}

func (s *Server) createES(w http.ResponseWriter, r *http.Request) {
	// Password on models.ESConfig is json:"-" (never echoed); accept it via map like updateES.
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	c := models.ESConfig{Enabled: true, TestStatus: "unknown"}
	if v, ok := body["name"].(string); ok {
		c.Name = v
	}
	if v, ok := body["url"].(string); ok {
		c.URL = v
	}
	if v, ok := body["username"].(string); ok {
		c.Username = v
	}
	if v, ok := body["password"].(string); ok {
		c.Password = v
	}
	if v, ok := body["use_ssl"].(bool); ok {
		c.UseSSL = v
	}
	if v, ok := body["skip_verify"].(bool); ok {
		c.SkipVerify = v
	}
	if v, ok := body["ca_certificate"].(string); ok {
		c.CACertificate = v
	}
	if v, ok := body["is_default"].(bool); ok {
		c.IsDefault = v
	}
	if v, ok := body["description"].(string); ok {
		c.Description = v
	}
	if v, ok := body["enabled"].(bool); ok {
		c.Enabled = v
	}
	if c.Name == "" || c.URL == "" {
		writeErr(w, 400, "name and url are required")
		return
	}
	if err := s.ES.Create(&c); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeCreated(w, c)
}

func (s *Server) updateES(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid config ID")
		return
	}
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	existing, err := s.ES.GetByID(id)
	if err != nil {
		writeErr(w, 404, "config not found")
		return
	}
	c := models.ESConfig{Name: existing.Name, URL: existing.URL, Username: existing.Username, Password: existing.Password,
		UseSSL: existing.UseSSL, SkipVerify: existing.SkipVerify, IsDefault: existing.IsDefault, Description: existing.Description, Enabled: existing.Enabled}
	if v, ok := body["name"].(string); ok {
		c.Name = v
	}
	if v, ok := body["url"].(string); ok {
		c.URL = v
	}
	if v, ok := body["username"].(string); ok {
		c.Username = v
	}
	if v, ok := body["password"].(string); ok {
		c.Password = v
	}
	if v, ok := body["use_ssl"].(bool); ok {
		c.UseSSL = v
	}
	if v, ok := body["skip_verify"].(bool); ok {
		c.SkipVerify = v
	}
	if v, ok := body["ca_certificate"].(string); ok {
		c.CACertificate = v
	}
	if v, ok := body["is_default"].(bool); ok {
		c.IsDefault = v
	}
	if v, ok := body["description"].(string); ok {
		c.Description = v
	}
	if v, ok := body["enabled"].(bool); ok {
		c.Enabled = v
	}
	if err := s.ES.Update(id, &c); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	updated, _ := s.ES.GetByID(id)
	writeOK(w, updated)
}

func (s *Server) deleteES(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid config ID")
		return
	}
	if err := s.ES.Delete(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) testES(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid config ID")
		return
	}
	c, err := s.ES.GetByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	qs, err := query.NewServiceFromConfig(c)
	if err != nil {
		_ = s.ES.UpdateTestResult(id, "failed", err.Error())
		writeJSON(w, 500, map[string]any{"success": false, "error": err.Error()})
		return
	}
	if err := qs.TestConnection(r.Context()); err != nil {
		_ = s.ES.UpdateTestResult(id, "failed", err.Error())
		writeJSON(w, 500, map[string]any{"success": false, "error": err.Error()})
		return
	}
	_ = s.ES.UpdateTestResult(id, "success", "")
	writeJSON(w, 200, map[string]any{"success": true, "message": "connection test succeeded"})
}

func (s *Server) defaultES(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid config ID")
		return
	}
	if err := s.ES.SetDefault(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"success": true})
}

func (s *Server) listChannels(w http.ResponseWriter, _ *http.Request) {
	list, err := s.Channels.GetAll()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeItems(w, list)
}

func (s *Server) getChannel(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid channel ID")
		return
	}
	c, err := s.Channels.GetByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeOK(w, c)
}

func (s *Server) createChannel(w http.ResponseWriter, r *http.Request) {
	var c models.Channel
	if err := decodeJSON(r, &c); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.Channels.Create(&c); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeCreated(w, c)
}

func (s *Server) updateChannel(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid channel ID")
		return
	}
	var c models.Channel
	if err := decodeJSON(r, &c); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.Channels.Update(id, &c); err != nil {
		writeStoreErr(w, err)
		return
	}
	updated, _ := s.Channels.GetByID(id)
	writeOK(w, updated)
}

func (s *Server) deleteChannel(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid channel ID")
		return
	}
	if err := s.Channels.Delete(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) testChannel(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid channel ID")
		return
	}
	c, err := s.Channels.GetByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	if err := notifier.CheckWebhookURL(c.WebhookURL); err != nil {
		_ = s.Channels.UpdateTestResult(id, "failed", err.Error())
		writeJSON(w, 400, map[string]any{"success": false, "error": err.Error()})
		return
	}
	teams := c.Type == models.ChannelTeams
	var payload any
	if teams {
		payload = notifier.BuildTeamsTestPayload(c.WebhookURL)
	} else {
		payload = map[string]any{"msg_type": "text", "content": map[string]string{"text": "测试消息：KKELK 连接测试"}}
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, c.WebhookURL, strings.NewReader(string(body)))
	if err != nil {
		_ = s.Channels.UpdateTestResult(id, "failed", err.Error())
		writeJSON(w, 500, map[string]any{"success": false, "error": err.Error()})
		return
	}
	traceid.Inject(req)
	req.Header.Set("Content-Type", "application/json")
	resp, err := notifier.HTTP().Do(req)
	if err != nil {
		_ = s.Channels.UpdateTestResult(id, "failed", err.Error())
		writeJSON(w, 500, map[string]any{"success": false, "error": err.Error()})
		return
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if teams {
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			_ = s.Channels.UpdateTestResult(id, "success", "")
			writeJSON(w, 200, map[string]any{"success": true, "message": "Teams webhook test succeeded"})
			return
		}
		errMsg := fmt.Sprintf("Teams 返回 HTTP %d", resp.StatusCode)
		if t := strings.TrimSpace(string(respBody)); t != "" {
			errMsg = t
		}
		_ = s.Channels.UpdateTestResult(id, "failed", errMsg)
		writeJSON(w, 500, map[string]any{"success": false, "error": errMsg})
		return
	}
	var result map[string]any
	_ = json.Unmarshal(respBody, &result)
	if resp.StatusCode == 200 {
		if code, ok := result["code"].(float64); ok && code == 0 {
			_ = s.Channels.UpdateTestResult(id, "success", "")
			writeJSON(w, 200, map[string]any{"success": true, "message": "webhook test succeeded"})
			return
		}
	}
	errMsg := "Lark API 返回错误"
	if msg, ok := result["msg"].(string); ok {
		errMsg = msg
	}
	_ = s.Channels.UpdateTestResult(id, "failed", errMsg)
	writeJSON(w, 500, map[string]any{"success": false, "error": errMsg})
}

func (s *Server) defaultChannel(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid channel ID")
		return
	}
	if err := s.Channels.SetDefault(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"success": true})
}

func (s *Server) getCleanup(w http.ResponseWriter, _ *http.Request) {
	c, err := s.System.GetCleanupConfig()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeOK(w, c)
}

func (s *Server) putCleanup(w http.ResponseWriter, r *http.Request) {
	var c models.CleanupConfig
	if err := decodeJSON(r, &c); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.System.UpdateCleanupConfig(&c); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeOK(w, c)
}

func (s *Server) manualCleanup(w http.ResponseWriter, _ *http.Request) {
	c, err := s.System.GetCleanupConfig()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	n, err := s.Alerts.CleanupOldData(time.Duration(c.RetentionDays) * 24 * time.Hour)
	if err != nil {
		_ = s.System.UpdateCleanupExecutionStatus("failed", err.Error())
		writeErr(w, 500, err.Error())
		return
	}
	msg := fmt.Sprintf("deleted %d alert records", n)
	if n == 0 {
		msg = "nothing to clean up"
	}
	_ = s.System.UpdateCleanupExecutionStatus("success", msg)
	writeJSON(w, 200, map[string]any{"message": "cleanup finished", "deleted_count": n, "retention_days": c.RetentionDays})
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	if !s.requireAnyPerm(w, r, "users:read", "users:write") {
		return
	}
	list, err := s.Auth.ListUsers()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	for i := range list {
		list[i].Password = ""
		list[i].FillAuthType()
	}
	writeItems(w, list)
}

func (s *Server) getUser(w http.ResponseWriter, r *http.Request) {
	if !s.requireAnyPerm(w, r, "users:read", "users:write") {
		return
	}
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid user ID")
		return
	}
	u, err := s.Auth.GetUserByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeOK(w, redactUser(u))
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, "users:write") {
		return
	}
	var req struct {
		Username string          `json:"username"`
		Password string          `json:"password"`
		Email    string          `json:"email"`
		Role     models.UserRole `json:"role"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	u, err := s.Auth.CreateUser(req.Username, req.Password, req.Email, req.Role)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeCreated(w, redactUser(u))
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, "users:write") {
		return
	}
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid user ID")
		return
	}
	var body struct {
		Email   *string          `json:"email"`
		Role    *models.UserRole `json:"role"`
		Enabled *bool            `json:"enabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	u, err := s.Auth.UpdateUser(id, auth.UpdateUserInput{Email: body.Email, Role: body.Role, Enabled: body.Enabled})
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeOK(w, redactUser(u))
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, "users:write") {
		return
	}
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid user ID")
		return
	}
	if err := s.Auth.DeleteUser(actorID(r), id); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	if !s.requirePerm(w, r, "users:write") {
		return
	}
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid user ID")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := s.Auth.ResetPassword(id, req.Password); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) listAdminSSO(w http.ResponseWriter, _ *http.Request) {
	list, err := s.SSO.ListAll()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeItems(w, list)
}

func (s *Server) createSSO(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type    string         `json:"type"`
		Name    string         `json:"name"`
		Enabled bool           `json:"enabled"`
		Config  map[string]any `json:"config"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	b, _ := json.Marshal(req.Config)
	p := &models.SSOProvider{Type: req.Type, Name: req.Name, Enabled: req.Enabled, ConfigJSON: string(b)}
	created, err := s.SSO.CreateProvider(p)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeCreated(w, created)
}

func (s *Server) updateSSO(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid id")
		return
	}
	var req struct {
		Type    string         `json:"type"`
		Name    string         `json:"name"`
		Enabled bool           `json:"enabled"`
		Config  map[string]any `json:"config"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	b, _ := json.Marshal(req.Config)
	p := &models.SSOProvider{ID: id, Type: req.Type, Name: req.Name, Enabled: req.Enabled, ConfigJSON: string(b)}
	if err := s.SSO.UpdateProvider(p); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) toggleSSO(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid id")
		return
	}
	p, err := s.SSO.GetByID(id)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	if err := s.SSO.SetEnabled(id, !p.Enabled); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) deleteSSO(w http.ResponseWriter, r *http.Request) {
	id, err := uintParam(r, "id")
	if err != nil {
		writeErr(w, 400, "invalid id")
		return
	}
	if err := s.SSO.DeleteProvider(id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
