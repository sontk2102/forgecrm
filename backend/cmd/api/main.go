// Command api runs the ForgeCRM HTTP API.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forgecrm/internal/bootstrap"
	"forgecrm/internal/platform/config"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/platform/httpserver"
	"forgecrm/internal/platform/observability"
	"forgecrm/internal/platform/seed"
)

func main() {
	log := observability.NewLogger("forgecrm-api")
	cfg, err := config.Load()
	if err != nil {
		log.Error("load config failed", "error", err.Error())
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL, cfg.DBSchema)
	if err != nil {
		log.Error("connect database failed", "error", err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool, cfg.DBSchema); err != nil {
		log.Error("migrate failed", "error", err.Error())
		os.Exit(1)
	}
	if cfg.SeedDemo {
		if err := seed.Run(ctx, pool, cfg.SeedPassword); err != nil {
			log.Error("seed failed", "error", err.Error())
			os.Exit(1)
		}
	}

	modules := bootstrap.BuildModules(pool, log)
	handler, err := bootstrap.NewAPIHandler(cfg, pool, modules, log)
	if err != nil {
		log.Error("build api handler failed", "error", err.Error())
		os.Exit(1)
	}
	log.Info("forgecrm api starting",
		"addr", cfg.HTTPAddr, "db_schema", cfg.DBSchema,
		"embed_worker", cfg.EmbedWorker, "environment", cfg.Environment)

	var workerDone <-chan struct{}
	if cfg.EmbedWorker {
		workerDone = bootstrap.StartEmbeddedWorker(ctx, pool, modules, log, cfg.WorkerPollEvery)
	}
	serveErr := httpserver.Serve(ctx, cfg.HTTPAddr, handler, log)
	if workerDone != nil {
		select {
		case <-workerDone:
		case <-time.After(5 * time.Second):
			log.Warn("embedded worker did not stop within 5s")
		}
	}
	if serveErr != nil {
		log.Error("api server failed", "error", serveErr.Error())
		os.Exit(1)
	}
}
