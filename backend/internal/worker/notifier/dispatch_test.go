// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kevin197011/kkelk/internal/models"
)

// hookServer answers like Lark (ok=true) or with HTTP 500, and records each body.
func hookServer(t *testing.T, ok bool, bodies *[]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*bodies = append(*bodies, string(b))
		if !ok {
			http.Error(w, "down", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":0,"msg":"success"}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func testFactory(url string, teams bool) *LarkClient {
	c := newClient(url, teams)
	c.skipWebhookCheck = true
	c.httpClient = http.DefaultClient
	return c
}

func send(rule *models.Rule) error {
	logs := []map[string]any{{"message": "boom"}}
	return dispatch(testFactory, rule, logs, 1, time.Now().Add(-time.Minute), time.Now(), 1)
}

func TestDispatchSendsToEveryEnabledChannel(t *testing.T) {
	var a, b, off, legacy []string
	rule := &models.Rule{
		ID: 1, Name: "disk-full", IndexPattern: "logs-*",
		LarkWebhook: hookServer(t, true, &legacy).URL,
		Channels: []models.Channel{
			{Name: "ops", Type: models.ChannelLark, Enabled: true, WebhookURL: hookServer(t, true, &a).URL},
			{Name: "dev", Type: models.ChannelLark, Enabled: true, WebhookURL: hookServer(t, true, &b).URL},
			{Name: "muted", Type: models.ChannelLark, Enabled: false, WebhookURL: hookServer(t, true, &off).URL},
		},
	}
	if err := send(rule); err != nil {
		t.Fatal(err)
	}
	if len(a) != 1 || len(b) != 1 {
		t.Fatalf("enabled channels hit a=%d b=%d", len(a), len(b))
	}
	if len(off) != 0 || len(legacy) != 0 {
		t.Fatalf("disabled=%d legacy=%d, want 0 when channels are bound", len(off), len(legacy))
	}
}

func TestDispatchPartialFailureStillSent(t *testing.T) {
	var good, bad []string
	rule := &models.Rule{Name: "r", Channels: []models.Channel{
		{Name: "down", Enabled: true, WebhookURL: hookServer(t, false, &bad).URL},
		{Name: "up", Enabled: true, WebhookURL: hookServer(t, true, &good).URL},
	}}
	if err := send(rule); err != nil {
		t.Fatalf("one success should count as sent: %v", err)
	}
}

func TestDispatchAllFailed(t *testing.T) {
	var bad []string
	rule := &models.Rule{Name: "r", Channels: []models.Channel{
		{Name: "down", Enabled: true, WebhookURL: hookServer(t, false, &bad).URL},
	}}
	err := send(rule)
	if err == nil || !strings.Contains(err.Error(), "channel down") {
		t.Fatalf("got %v", err)
	}
}

func TestDispatchFallsBackToLegacyWebhook(t *testing.T) {
	var legacy []string
	rule := &models.Rule{Name: "r", LarkWebhook: hookServer(t, true, &legacy).URL}
	if !HasTarget(rule) {
		t.Fatal("legacy webhook is a target")
	}
	if err := send(rule); err != nil {
		t.Fatal(err)
	}
	if len(legacy) != 1 {
		t.Fatalf("legacy hits=%d", len(legacy))
	}
}

func TestDispatchWithoutTarget(t *testing.T) {
	rule := &models.Rule{Name: "r", Channels: []models.Channel{{Name: "muted", Enabled: false, WebhookURL: "https://1.2.3.4/x"}}}
	if HasTarget(rule) {
		t.Fatal("disabled channel is not a target")
	}
	if err := send(rule); err == nil {
		t.Fatal("want error without target")
	}
}

func TestDispatchTeamsTypeUsesTeamsPayload(t *testing.T) {
	var bodies []string
	rule := &models.Rule{Name: "r", Channels: []models.Channel{
		{Name: "teams", Type: models.ChannelTeams, Enabled: true, WebhookURL: hookServer(t, true, &bodies).URL},
	}}
	if err := send(rule); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 || strings.Contains(bodies[0], `"msg_type"`) {
		t.Fatalf("want Teams card, got %v", bodies)
	}
}
