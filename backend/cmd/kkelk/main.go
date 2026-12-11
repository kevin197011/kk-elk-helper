// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	kklog "github.com/kevin/kk-aiops/kkcore/go/pkg/log"
	"github.com/kevin/kk-aiops/kkcore/go/pkg/otelx"
	kkspa "github.com/kevin/kk-aiops/kkcore/go/pkg/spa"
	"github.com/kevin197011/kkelk/internal/api"
	"github.com/kevin197011/kkelk/internal/config"
	"github.com/kevin197011/kkelk/internal/db"
	productmcp "github.com/kevin197011/kkelk/internal/mcp"
	"github.com/kevin197011/kkelk/internal/service/alert"
	"github.com/kevin197011/kkelk/internal/service/auth"
	"github.com/kevin197011/kkelk/internal/service/channel"
	es_config "github.com/kevin197011/kkelk/internal/service/esconfig"
	"github.com/kevin197011/kkelk/internal/service/query"
	"github.com/kevin197011/kkelk/internal/service/rule"
	"github.com/kevin197011/kkelk/internal/service/sso"
	system_config "github.com/kevin197011/kkelk/internal/service/systemconfig"
	"github.com/kevin197011/kkelk/internal/store"
	"github.com/kevin197011/kkelk/internal/worker/scheduler"
)

//go:embed all:static
var staticFS embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		stopOTel := otelx.Start(context.Background(), "kkelk")
		defer stopOTel(context.Background())
		if err := productmcp.Run(); err != nil {
			log.Fatal(err)
		}
		return
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	kklog.Init(kklog.Options{})

	sqlDB, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := otelx.Attach(context.Background(), sqlDB); err != nil {
		log.Printf("otel settings: %v", err)
	}
	stopOTel := otelx.Start(context.Background(), "kkelk")
	defer stopOTel(context.Background())
	st := store.New(sqlDB)
	if err := st.EnsureRBAC(context.Background()); err != nil {
		log.Fatal(err)
	}

	authSvc := auth.NewService(st, cfg.SessionSecret)
	if err := authSvc.InitDefaultAdmin(); err != nil {
		log.Fatal(err)
	}

	querySvc, err := query.NewService()
	if err != nil {
		log.Printf("default ES query client: %v", err)
	}
	ruleSvc := rule.NewService(st)
	alertSvc := alert.NewService(st)
	esSvc := es_config.NewService(st)
	channelSvc := channel.NewService(st)
	sysSvc := system_config.NewService(st)
	ssoSvc := sso.NewService(st)

	var sched *scheduler.Scheduler
	if cfg.Worker.Enabled {
		sched = scheduler.NewScheduler(
			ruleSvc, querySvc, esSvc, alertSvc, sysSvc,
			time.Duration(cfg.Worker.CheckInterval)*time.Second,
			cfg.Worker.RetryTimes, cfg.Worker.BatchSize, cfg.Worker.MaxConcurrency,
		)
		if err := sched.Start(); err != nil {
			log.Fatal(err)
		}
	}

	var staticHandler http.Handler
	if sub, err := fs.Sub(staticFS, "static"); err == nil {
		if _, err := fs.Stat(sub, "index.html"); err == nil {
			staticHandler = kkspa.Handler(sub)
		}
	}

	srvAPI := &api.Server{
		Cfg: cfg, Store: st, Auth: authSvc, SSO: ssoSvc,
		Rules: ruleSvc, Alerts: alertSvc, ES: esSvc, Channels: channelSvc, System: sysSvc,
		Query: querySvc, Static: staticHandler, MCP: productmcp.Handler(cfg.BaseURL),
	}

	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srvAPI.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("kkelk listening on %s (base %s)", cfg.ListenAddr, cfg.BaseURL)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-rootCtx.Done()
	if sched != nil {
		sched.Stop()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
}
