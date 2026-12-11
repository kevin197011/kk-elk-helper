// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package catalog

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

type Route struct {
	Method  string
	Path    string
	Summary string
}

func R(method, path, summary string) Route {
	return Route{Method: strings.ToUpper(method), Path: path, Summary: summary}
}

var paramRE = regexp.MustCompile(`\{([^}:]+)(?::\*)?\}`)

// ToolName builds a stable MCP tool id from method + path.
func ToolName(product, method, path string) string {
	p := path
	p = strings.TrimPrefix(p, "/api/v1")
	p = strings.TrimPrefix(p, "/api")
	p = strings.Trim(p, "/")
	p = strings.ReplaceAll(p, "{path:*}", "{path}")
	var parts []string
	parts = append(parts, product, strings.ToLower(method))
	for _, seg := range strings.Split(p, "/") {
		seg = paramRE.ReplaceAllString(seg, "$1")
		seg = strings.ReplaceAll(seg, "-", "_")
		if seg != "" {
			parts = append(parts, seg)
		}
	}
	return strings.Join(parts, "_")
}

// ExpandPath substitutes {id}, {path:*}, etc. Values are path-escaped per segment.
func ExpandPath(template string, params map[string]string) (string, error) {
	if params == nil {
		params = map[string]string{}
	}
	out := template
	if strings.Contains(out, "{path:*}") {
		raw, ok := params["path"]
		if !ok {
			return "", fmt.Errorf("path_params.path required for %s", template)
		}
		segs := strings.Split(raw, "/")
		for i, s := range segs {
			segs[i] = url.PathEscape(s)
		}
		out = strings.Replace(out, "{path:*}", strings.Join(segs, "/"), 1)
	}
	for k, v := range params {
		if k == "path" && strings.Contains(template, "{path:*}") {
			continue
		}
		placeholder := "{" + k + "}"
		if !strings.Contains(out, placeholder) {
			continue
		}
		out = strings.ReplaceAll(out, placeholder, url.PathEscape(v))
	}
	if strings.Contains(out, "{") {
		return "", fmt.Errorf("unresolved path params in %s (got %v)", template, params)
	}
	return out, nil
}
