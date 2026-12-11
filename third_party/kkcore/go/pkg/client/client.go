// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/config"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/otelx"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/traceid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	DefaultTimeout  = 120 * time.Second
	DefaultRetries  = 2
	defaultBackoff  = 50 * time.Millisecond
	maxResponseBody = 8 << 20
)

type Client struct {
	base    string
	token   string
	http    *http.Client
	retries int
	backoff time.Duration
}

type Option func(*Client)

func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if c.http == nil {
			c.http = &http.Client{}
		}
		cp := *c.http
		cp.Timeout = d
		c.http = &cp
	}
}

func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http = h
		}
	}
}

// WithRetries sets extra attempts for idempotent methods (GET/HEAD/OPTIONS).
// 0 disables retries.
func WithRetries(n int) Option {
	return func(c *Client) {
		if n < 0 {
			n = 0
		}
		c.retries = n
	}
}

func New(cfg config.Config, opts ...Option) *Client {
	c := &Client{
		base:    cfg.BaseURL,
		token:   cfg.Token,
		http:    &http.Client{Timeout: DefaultTimeout},
		retries: DefaultRetries,
		backoff: defaultBackoff,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.http == nil {
		c.http = &http.Client{Timeout: DefaultTimeout}
	}
	if otelx.Enabled() {
		c.http.Transport = otelx.Wrap(c.http.Transport)
	}
	return c
}

func (c *Client) Get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	return c.do(ctx, http.MethodGet, path, query, nil, nil)
}

func (c *Client) Post(ctx context.Context, path string, query url.Values, body any, headers http.Header) ([]byte, error) {
	return c.do(ctx, http.MethodPost, path, query, body, headers)
}

func (c *Client) Put(ctx context.Context, path string, query url.Values, body any, headers http.Header) ([]byte, error) {
	return c.do(ctx, http.MethodPut, path, query, body, headers)
}

func (c *Client) Patch(ctx context.Context, path string, query url.Values, body any, headers http.Header) ([]byte, error) {
	return c.do(ctx, http.MethodPatch, path, query, body, headers)
}

func (c *Client) Delete(ctx context.Context, path string, query url.Values, headers http.Header) ([]byte, error) {
	return c.do(ctx, http.MethodDelete, path, query, nil, headers)
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, headers http.Header) ([]byte, error) {
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload = b
	}
	attempts := 1
	if idempotent(method) && c.retries > 0 {
		attempts = c.retries + 1
	}
	var last error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			d := c.backoff * time.Duration(i)
			if d <= 0 {
				d = defaultBackoff
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(d):
			}
		}
		data, err := c.roundTrip(ctx, method, u, payload, headers)
		if err == nil {
			return data, nil
		}
		last = err
		if !retryable(err) {
			return nil, err
		}
	}
	return nil, last
}

func (c *Client) roundTrip(ctx context.Context, method, u string, payload []byte, headers http.Header) ([]byte, error) {
	var rdr io.Reader
	if payload != nil {
		rdr = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rdr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	traceid.Inject(req)
	for k, vs := range headers {
		if http.CanonicalHeaderKey(k) == "Authorization" {
			continue
		}
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxResponseBody {
		return nil, fmt.Errorf("HTTP %d: response body exceeds %d bytes", resp.StatusCode, maxResponseBody)
	}
	if resp.StatusCode >= 400 {
		return nil, newHTTPError(resp.StatusCode, data)
	}
	return data, nil
}

func idempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func retryable(err error) bool {
	var he *HTTPError
	if errors.As(err, &he) {
		return he.Status == http.StatusBadGateway ||
			he.Status == http.StatusServiceUnavailable ||
			he.Status == http.StatusGatewayTimeout
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	return false
}

func TextResult(data []byte, err error) (*mcp.CallToolResult, struct{}, error) {
	if err != nil {
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
		}, struct{}{}, nil
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		text = "(empty response)"
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}, struct{}{}, nil
}

// HTTPError is a ≥400 response. Error() stays "HTTP {status}: {body}" so
// existing MCP/string callers do not break. Code/Message/TraceID are extra.
type HTTPError struct {
	Status  int
	Code    string
	Message string
	TraceID string
	Body    []byte
}

func (e *HTTPError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("HTTP %d: %s", e.Status, strings.TrimSpace(string(e.Body)))
}

func newHTTPError(status int, body []byte) *HTTPError {
	e := &HTTPError{Status: status, Body: body}
	var env struct {
		ErrorCode string `json:"error_code"`
		Message   string `json:"message"`
		TraceID   string `json:"trace_id"`
	}
	if json.Unmarshal(body, &env) == nil {
		e.Code = env.ErrorCode
		e.Message = env.Message
		e.TraceID = env.TraceID
	}
	return e
}
