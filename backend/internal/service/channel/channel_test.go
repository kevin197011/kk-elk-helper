// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package channel

import (
	"testing"

	"github.com/kevin197011/kkelk/internal/models"
)

func TestPrepareType(t *testing.T) {
	cases := []struct {
		typ, url, want string
	}{
		{"", "https://open.larksuite.com/open-apis/bot/v2/hook/x", models.ChannelLark},
		{"", "https://prod-01.westus.logic.azure.com/workflows/a/triggers/manual/paths/invoke", models.ChannelTeams},
		{" Teams ", "https://1.2.3.4/hook", models.ChannelTeams},
		{"lark", "https://1.2.3.4/hook", models.ChannelLark},
	}
	for _, c := range cases {
		ch := models.Channel{Type: c.typ, WebhookURL: c.url}
		if err := prepare(&ch); err != nil {
			t.Fatalf("%q %s: %v", c.typ, c.url, err)
		}
		if ch.Type != c.want {
			t.Fatalf("%q %s: type=%s want %s", c.typ, c.url, ch.Type, c.want)
		}
	}
}

func TestPrepareRejects(t *testing.T) {
	for _, ch := range []models.Channel{
		{Type: "slack", WebhookURL: "https://1.2.3.4/hook"},
		{Type: "lark", WebhookURL: "http://127.0.0.1/hook"},
	} {
		if err := prepare(&ch); err == nil {
			t.Fatalf("accepted %+v", ch)
		}
	}
}

func TestDecryptReportsTeamsForMigratedRows(t *testing.T) {
	ch := models.Channel{Type: models.ChannelLark, WebhookURL: "https://outlook.office.com/webhook/abc"}
	if err := Decrypt(&ch); err != nil {
		t.Fatal(err)
	}
	if ch.Type != models.ChannelTeams {
		t.Fatalf("type=%s", ch.Type)
	}
}
