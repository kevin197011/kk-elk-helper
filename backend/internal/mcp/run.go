// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package mcp

import (
	"net/http"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/bridge"
)

func opts() bridge.Options {
	return bridge.Options{
		Product:     "kkelk",
		DefaultURL:  "http://localhost:8096",
		OpenAPIPath: "/api/v1/openapi.json",
		Routes:      Routes(),
	}
}

func Handler(baseURL string) http.Handler {
	return bridge.NewSSEHandler(opts(), baseURL)
}

func Run() error {
	return bridge.RunStdio(opts())
}
