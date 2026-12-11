// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCheckWebhookURL(t *testing.T) {
	allow := "https://1.2.3.4/open-apis/bot/v2/hook/demo"
	if err := CheckWebhookURL(allow); err != nil {
		t.Fatalf("public address: %v", err)
	}
	for _, raw := range []string{
		"http://127.0.0.1/hook",
		"http://10.0.0.8/hook",
		"http://169.254.169.254/computeMetadata/v1/",
		"http://[::1]/hook",
		"https://user:pass@1.2.3.4/hook",
		"file:///etc/passwd",
		"http://localhost/hook",
	} {
		if err := CheckWebhookURL(raw); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestHTTPRefusesLoopback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("loopback webhook was reached")
	}))
	defer srv.Close()
	_, err := HTTP().Get(srv.URL)
	if err == nil || !strings.Contains(err.Error(), "不允许") {
		t.Fatalf("got %v", err)
	}
}

func TestSendAlertDeliversRuleHit(t *testing.T) {
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":0,"msg":"success"}`)
	}))
	defer srv.Close()

	lc := NewLarkClient(srv.URL)
	lc.skipWebhookCheck = true
	lc.httpClient = srv.Client()

	err := lc.SendAlert("disk-full", "logs-*", []map[string]any{{"message": "boom"}}, 1, time.Now().Add(-time.Minute), time.Now(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "disk-full") {
		t.Fatalf("body missing rule name: %s", body)
	}
	var msg map[string]any
	if err := json.Unmarshal(body, &msg); err != nil {
		t.Fatal(err)
	}
	if msg["msg_type"] != "interactive" {
		t.Fatalf("msg_type=%v", msg["msg_type"])
	}
}
