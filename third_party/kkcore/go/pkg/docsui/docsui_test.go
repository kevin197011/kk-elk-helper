// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package docsui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMarkdownPageThemeTokens(t *testing.T) {
	html := string(MarkdownPage(Options{Title: "KK DVR 接入文档", ConsoleHref: "/"}))
	for _, want := range []string{
		`data-theme`,
		`kk_theme`,
		`[data-theme="dark"]`,
		`--bg-elevated`,
		`KK DVR 接入文档`,
		`kk-docs-toc`,
		`marked@15.0.7`,
		`href="/"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(html, "#f4f6f9") {
		t.Fatal("must not hardcode legacy light-only bg")
	}
}


func TestWriteMarkdownHeaders(t *testing.T) {
	rr := httptest.NewRecorder()
	WriteMarkdown(rr, Options{Title: "T"})
	if rr.Code != http.StatusOK {
		t.Fatal(rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("ct %s", ct)
	}
}
