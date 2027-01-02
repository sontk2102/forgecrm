// Command worker runs the ForgeCRM background worker: outbox automation
// dispatch and CSV import processing.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"forgecrm/internal/bootstrap"
	"forgecrm/internal/platform/config"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/platform/observability"
	"forgecrm/internal/platform/seed"
)

func main() {
	log := observability.NewLogger("forgecrm-worker")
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
	worker := bootstrap.NewWorker(pool, modules, log, cfg.WorkerPollEvery)
	if err := worker.Run(ctx); err != nil {
		log.Error("worker failed", "error", err.Error())
		os.Exit(1)
	}
}
