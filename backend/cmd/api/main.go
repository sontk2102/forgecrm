// Command api runs the ForgeCRM HTTP API.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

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

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("connect database failed", "error", err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(ctx, pool); err != nil {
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
	handler := bootstrap.NewAPIHandler(cfg, pool, modules, log)
	if err := httpserver.Serve(ctx, cfg.HTTPAddr, handler, log); err != nil {
		log.Error("api server failed", "error", err.Error())
		os.Exit(1)
	}
}
