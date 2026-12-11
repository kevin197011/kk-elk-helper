// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package log

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseLevel(t *testing.T) {
	if ParseLevel("debug") != slog.LevelDebug {
		t.Fatal("debug")
	}
	if ParseLevel("unknown") != slog.LevelInfo {
		t.Fatal("default info")
	}
}

func TestParseFormat(t *testing.T) {
	if ParseFormat("json") != "json" {
		t.Fatal("json")
	}
	if ParseFormat("plain") != "text" {
		t.Fatal("plain -> text")
	}
}

func TestAccessLogAllowsHijack(t *testing.T) {
	errCh := make(chan error, 1)
	h := AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			errCh <- errors.New("AccessLog writer is not http.Hijacker")
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			errCh <- err
			return
		}
		_, _ = conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\n\r\n"))
		_ = conn.Close()
		errCh <- nil
	}))
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}
