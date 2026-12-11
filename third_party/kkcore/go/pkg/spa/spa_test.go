// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package spa

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHandlerFaviconICOServesSVG(t *testing.T) {
	mark := []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	fsys := fstest.MapFS{
		"index.html":  {Data: []byte("<!doctype html>")},
		"favicon.svg": {Data: mark},
	}
	h := Handler(fsys)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.ico", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("content-type %q", ct)
	}
	if rec.Body.String() != string(mark) {
		t.Fatalf("body %q", rec.Body.String())
	}
}

func TestHandlerServesStaticBeforeFallback(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><html></html>")},
		"favicon.svg":   {Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	h := Handler(fsys)

	t.Run("static", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("status = %d", rr.Code)
		}
		if !strings.Contains(rr.Body.String(), "<svg") {
			t.Fatalf("body = %q", rr.Body.String())
		}
	})

	t.Run("spa fallback", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/domains", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("status = %d", rr.Code)
		}
		if !strings.Contains(rr.Body.String(), "<!doctype html>") {
			t.Fatalf("body = %q", rr.Body.String())
		}
		if rr.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("cache-control %q", rr.Header().Get("Cache-Control"))
		}
	})

	t.Run("asset file still served", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("status = %d", rr.Code)
		}
		if !strings.Contains(rr.Body.String(), "console.log") {
			t.Fatalf("body = %q", rr.Body.String())
		}
	})

	t.Run("assets dir falls back to spa", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/assets", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("status = %d", rr.Code)
		}
		if !strings.Contains(rr.Body.String(), "<!doctype html>") {
			t.Fatalf("body = %q", rr.Body.String())
		}
		if rr.Header().Get("Cache-Control") != "no-cache" {
			t.Fatalf("cache-control %q", rr.Header().Get("Cache-Control"))
		}
	})

	t.Run("missing asset file is 404 not html", func(t *testing.T) {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/assets/flv-missing.js", nil))
		if rr.Code != http.StatusNotFound {
			t.Fatalf("status = %d body=%q", rr.Code, rr.Body.String())
		}
		if ct := rr.Header().Get("Content-Type"); strings.Contains(ct, "text/html") {
			t.Fatalf("content-type must not be html for missing chunk: %q", ct)
		}
	})
}
