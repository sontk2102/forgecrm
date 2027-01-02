package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// StartEmbeddedWorker runs the background worker in a goroutine of the API
// process. Production free tiers often have no separate worker service, so
// automation/import processing rides along with the web service when
// EMBED_WORKER=true. The returned channel closes when the worker stops.
func StartEmbeddedWorker(ctx context.Context, pool *pgxpool.Pool, modules *Modules, log *slog.Logger, poll time.Duration) <-chan struct{} {
	done := make(chan struct{})
	worker := NewWorker(pool, modules, log, poll)
	go func() {
		defer close(done)
		log.Info("embedded worker enabled")
		if err := worker.Run(ctx); err != nil {
			log.Error("embedded worker failed", "error", err.Error())
		}
	}()
	return done
}
