// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package httpserver

import (
	"net/http"
	"path"
	"strings"
	"sync/atomic"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/apiresponse"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/i18n"
)

// Starting holds the listen socket open while slow startup work runs.
// Browser navigations get a 200 page so a reverse proxy does not replace
// a refused connection with its own 502. API calls get 503 STARTING.
type Starting struct {
	ready atomic.Bool
}

// NewStarting returns a gate that is closed until SetReady.
func NewStarting() *Starting {
	return &Starting{}
}

// SetReady opens the gate. Later calls are no-ops.
func (s *Starting) SetReady() {
	if s == nil {
		return
	}
	s.ready.Store(true)
}

// Ready reports whether startup work has finished.
func (s *Starting) Ready() bool {
	return s != nil && s.ready.Load()
}

// Handler serves the starting page until SetReady, then forwards to next.
// GET /health and GET /version always reach next (liveness and build stamp).
func (s *Starting) Handler(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Ready() || liveDuringStart(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		if startingPage(r) {
			writeStartingPage(w, r)
			return
		}
		w.Header().Set("Retry-After", "3")
		w.Header().Set("Cache-Control", "no-store")
		i18n.Bind(w, r)
		apiresponse.WriteError(w, http.StatusServiceUnavailable, "STARTING", "service is starting")
	})
}

func liveDuringStart(p string) bool {
	return p == "/health" || p == "/version"
}

func startingPage(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	p := r.URL.Path
	if p == "" {
		p = "/"
	}
	if strings.HasPrefix(p, "/api/") || p == "/api" || strings.HasPrefix(p, "/mcp") || strings.HasPrefix(p, "/.well-known/") {
		return false
	}
	if strings.Contains(path.Base(p), ".") {
		return false
	}
	return true
}

func writeStartingPage(w http.ResponseWriter, r *http.Request) {
	en := i18n.FromAcceptLanguage(r.Header.Get("Accept-Language")) == i18n.LangEN
	title, body := "正在启动", "正在加载数据，请稍候。此页会自动刷新。"
	if en {
		title, body = "Starting", "Loading data. This page refreshes automatically."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Retry-After", "3")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Refresh", "3")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write([]byte(`<!doctype html>
<html lang="` + map[bool]string{true: "en", false: "zh-CN"}[en] + `"><head>
<meta charset="utf-8"/>
<meta name="viewport" content="width=device-width, initial-scale=1"/>
<meta http-equiv="refresh" content="3"/>
<title>` + title + `</title>
<style>
body{margin:0;min-height:100vh;display:grid;place-items:center;background:#0e141b;color:#e8eef4;font:16px/1.5 system-ui,sans-serif}
main{text-align:center;padding:24px}
h1{font-size:1.25rem;font-weight:600;margin:0 0 8px}
p{margin:0;color:#9aabba}
.spin{width:28px;height:28px;margin:0 auto 16px;border:3px solid #2a3848;border-top-color:#3d8bfd;border-radius:50%;animation:s .8s linear infinite}
@keyframes s{to{transform:rotate(360deg)}}
@media (prefers-reduced-motion:reduce){.spin{animation:none}}
</style></head><body><main>
<div class="spin" aria-hidden="true"></div>
<h1>` + title + `</h1>
<p>` + body + `</p>
</main></body></html>`))
}
