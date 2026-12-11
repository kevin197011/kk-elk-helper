// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package bridge

import (
	"context"
	"log"
	"os"

	"github.com/kevin/kk-aiops/kkcore/go/pkg/catalog"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/client"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/config"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/register"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Options configures an embedded stdio MCP server for a KK product binary.
type Options struct {
	Product     string
	DefaultURL  string
	Routes      []catalog.Route
	OpenAPIPath string
}

// RunStdio starts MCP over stdio, calling the product REST API via Bearer token env vars.
func RunStdio(opts Options) error {
	cfg, err := config.Load(opts.Product, opts.DefaultURL)
	if err != nil {
		return err
	}
	log.SetOutput(os.Stderr)
	api := client.New(cfg)
	server := mcp.NewServer(&mcp.Implementation{
		Name:    cfg.Product + "-mcp",
		Version: "1.0.0",
	}, nil)
	register.Product(server, api, cfg.Product, opts.Routes, opts.OpenAPIPath)
	return server.Run(context.Background(), &mcp.StdioTransport{})
}
