// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package register

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/catalog"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type empty struct{}

// CallInput is the universal input for auto-generated API tools.
// Body is `any` (not json.RawMessage): []byte becomes JSON Schema array-of-integer
// and rejects real JSON objects from LLM/MCP clients.
type CallInput struct {
	PathParams map[string]string `json:"path_params,omitempty" jsonschema:"URL placeholders such as id, provider, module, action, rid, project, app, version, path, upload_id, part, user_id, iid. For kkmcp provider must be a registered id (gcp|jumpserver|ssh|victoriametrics|n9e|openobserve), not a display name. Omit when the path has none."`
	// any, not map[string]string: models send limit/page as JSON numbers.
	// map[string]string becomes additionalProperties type string and rejects them.
	Query   map[string]any    `json:"query,omitempty" jsonschema:"URL query parameters. Numbers and booleans are sent as strings. Search text is q for example q=mysql."`
	Body    any               `json:"body,omitempty" jsonschema:"JSON request body object or array for POST PATCH PUT"`
	Headers map[string]string `json:"headers,omitempty" jsonschema:"extra headers Idempotency-Key If-Match"`
}

func Product(s *mcp.Server, c *client.Client, product string, routes []catalog.Route, openapiPath string) {
	seen := map[string]struct{}{}
	for _, route := range routes {
		name := catalog.ToolName(product, route.Method, route.Path)
		if _, dup := seen[name]; dup {
			panic("duplicate MCP tool: " + name)
		}
		seen[name] = struct{}{}
		r := route
		desc := r.Summary + " [" + r.Method + " " + r.Path + "]"
		mcp.AddTool(s, &mcp.Tool{Name: name, Description: desc}, func(ctx context.Context, req *mcp.CallToolRequest, in CallInput) (*mcp.CallToolResult, empty, error) {
			path, err := catalog.ExpandPath(r.Path, in.PathParams)
			if err != nil {
				out, _, e := client.TextResult(nil, err)
				return out, empty{}, e
			}
			qs, err := stringifyQuery(in.Query)
			if err != nil {
				out, _, e := client.TextResult(nil, err)
				return out, empty{}, e
			}
			q := mapToValues(qs)
			hdr := mapToHeader(in.Headers)
			body := normalizeBody(in.Body)
			var data []byte
			switch r.Method {
			case http.MethodGet:
				data, err = c.Get(ctx, path, q)
			case http.MethodPost:
				data, err = c.Post(ctx, path, q, body, hdr)
			case http.MethodPut:
				data, err = c.Put(ctx, path, q, body, hdr)
			case http.MethodPatch:
				data, err = c.Patch(ctx, path, q, body, hdr)
			case http.MethodDelete:
				data, err = c.Delete(ctx, path, q, hdr)
			default:
				err = catalog.ErrUnsupportedMethod(r.Method)
			}
			out, _, e := client.TextResult(data, err)
			return out, empty{}, e
		})
	}
	if openapiPath != "" {
		path := openapiPath
		mcp.AddTool(s, &mcp.Tool{
			Name:        product + "_openapi",
			Description: "Fetch OpenAPI specification JSON/YAML for " + product,
		}, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, empty, error) {
			data, err := c.Get(ctx, path, nil)
			out, _, e := client.TextResult(data, err)
			return out, empty{}, e
		})
	}
}

// stringifyQuery turns JSON scalars into query strings. Nested values are rejected.
func stringifyQuery(m map[string]any) (map[string]string, error) {
	if len(m) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		if v == nil {
			continue
		}
		switch x := v.(type) {
		case string:
			out[k] = x
		case bool:
			out[k] = strconv.FormatBool(x)
		case float64:
			out[k] = strconv.FormatFloat(x, 'f', -1, 64)
		case json.Number:
			out[k] = x.String()
		default:
			return nil, fmt.Errorf("query %s must be a string, number, or boolean", k)
		}
	}
	return out, nil
}

func mapToValues(m map[string]string) url.Values {
	if len(m) == 0 {
		return nil
	}
	q := url.Values{}
	for k, v := range m {
		q.Set(k, v)
	}
	return q
}

func mapToHeader(m map[string]string) http.Header {
	if len(m) == 0 {
		return nil
	}
	h := make(http.Header)
	for k, v := range m {
		if v != "" {
			h.Set(k, v)
		}
	}
	return h
}

// normalizeBody accepts object/array from MCP, or a JSON string, or raw bytes.
func normalizeBody(v any) any {
	if v == nil {
		return nil
	}
	switch b := v.(type) {
	case string:
		s := strings.TrimSpace(b)
		if s == "" || s == "null" {
			return nil
		}
		var parsed any
		if err := json.Unmarshal([]byte(s), &parsed); err == nil {
			return parsed
		}
		return b
	case []byte:
		if len(b) == 0 || string(b) == "null" {
			return nil
		}
		var parsed any
		if err := json.Unmarshal(b, &parsed); err == nil {
			return parsed
		}
		return json.RawMessage(b)
	case json.RawMessage:
		if len(b) == 0 || string(b) == "null" {
			return nil
		}
		return b
	default:
		return v
	}
}
