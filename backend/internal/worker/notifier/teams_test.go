// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsTeamsWebhook(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://prod-12.westus.logic.azure.com:443/workflows/abc/triggers/manual/paths/invoke", true},
		{"https://default123.webhook.office.com/webhookb2/xxx", true},
		{"https://outlook.office.com/webhook/abc", true},
		{"https://open.feishu.cn/open-apis/bot/v2/hook/xxx", false},
		{"https://example.com/hook", false},
	}
	for _, tc := range cases {
		if got := IsTeamsWebhook(tc.url); got != tc.want {
			t.Fatalf("IsTeamsWebhook(%q)=%v want %v", tc.url, got, tc.want)
		}
	}
}

func TestBuildTeamsAlertPayload_Workflows(t *testing.T) {
	url := "https://prod-12.westus.logic.azure.com/workflows/abc/triggers/manual/paths/invoke"
	p := buildTeamsAlertPayload("rule-a", "logs-*", []map[string]interface{}{{"message": "boom"}}, 1, time.Unix(0, 0).UTC(), time.Unix(60, 0).UTC(), url)
	if p["type"] != "message" {
		t.Fatalf("type=%v", p["type"])
	}
	atts, ok := p["attachments"].([]interface{})
	if !ok || len(atts) != 1 {
		t.Fatalf("attachments=%v", p["attachments"])
	}
}

func TestBuildTeamsAlertPayload_Office(t *testing.T) {
	url := "https://default.webhook.office.com/webhookb2/xxx"
	p := buildTeamsAlertPayload("rule-a", "logs-*", nil, 0, time.Unix(0, 0).UTC(), time.Unix(60, 0).UTC(), url)
	if p["@type"] != "MessageCard" {
		t.Fatalf("@type=%v", p["@type"])
	}
}

func TestSendAlert_TeamsAccepted(t *testing.T) {
	var got map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	lc := NewLarkClient(srv.URL)
	lc.skipWebhookCheck = true
	lc.teams = true
	lc.httpClient = srv.Client()
	err := lc.SendAlert("rule-a", "logs-*", []map[string]interface{}{{"message": "err"}}, 1, time.Unix(0, 0).UTC(), time.Unix(60, 0).UTC(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got["type"] != "message" {
		// teams uses webhook URL host for Workflows vs MessageCard; httptest → MessageCard
		if got["@type"] != "MessageCard" {
			t.Fatalf("payload=%v", got)
		}
	}
}

func TestBuildTeamsTestPayload_Workflows(t *testing.T) {
	p := BuildTeamsTestPayload("https://prod.westus.logic.azure.com/workflows/x/triggers/manual/paths/invoke")
	if p["type"] != "message" {
		t.Fatalf("%v", p)
	}
}
