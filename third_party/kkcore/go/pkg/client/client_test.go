// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/config"
)

func testClient(ts *httptest.Server, opts ...Option) *Client {
	opts = append([]Option{WithRetries(2)}, opts...)
	return New(config.Config{BaseURL: ts.URL, Token: "t"}, opts...)
}

func TestGetRetriesThenOK(t *testing.T) {
	var n atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if n.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error_code":"NOT_READY","message":"busy"}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(ts.Close)

	c := testClient(ts, func(cl *Client) { cl.backoff = 1 })
	data, err := c.Get(context.Background(), "/x", nil)
	if err != nil {
		t.Fatal(err)
	}
	if n.Load() != 3 {
		t.Fatalf("attempts %d", n.Load())
	}
	if string(data) != `{"ok":true}` {
		t.Fatalf("body %s", data)
	}
}

func TestPostDoesNotRetry(t *testing.T) {
	var n atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error_code":"NOT_READY","message":"busy"}`))
	}))
	t.Cleanup(ts.Close)

	c := testClient(ts, func(cl *Client) { cl.backoff = 1 })
	_, err := c.Post(context.Background(), "/x", nil, map[string]string{"a": "b"}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if n.Load() != 1 {
		t.Fatalf("attempts %d", n.Load())
	}
}

func TestHTTPErrorDecode(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error_code": "BAD_REQUEST",
			"message":    "bad field",
			"trace_id":   "abc",
		})
	}))
	t.Cleanup(ts.Close)

	c := testClient(ts, WithRetries(0))
	_, err := c.Get(context.Background(), "/x", nil)
	var he *HTTPError
	if !errors.As(err, &he) {
		t.Fatalf("type %T %v", err, err)
	}
	if he.Status != 400 || he.Code != "BAD_REQUEST" || he.Message != "bad field" || he.TraceID != "abc" {
		t.Fatalf("%#v", he)
	}
	if err.Error()[:8] != "HTTP 400" {
		t.Fatalf("Error() %q", err.Error())
	}
}

func TestResponseBodyCap(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(make([]byte, maxResponseBody+1))
	}))
	t.Cleanup(ts.Close)
	c := testClient(ts, WithRetries(0))
	_, err := c.Get(context.Background(), "/x", nil)
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("cap: %v", err)
	}
}
