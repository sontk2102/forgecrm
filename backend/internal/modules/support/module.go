// Package support wires the tickets module.
package support

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/support/application"
	supportpg "forgecrm/internal/modules/support/infrastructure/postgres"
	supporthttp "forgecrm/internal/modules/support/transport/http"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/platform/outbox"
	"forgecrm/internal/shared/kernel"
)

func Register(mux *http.ServeMux, pool *pgxpool.Pool, clock kernel.Clock, log *slog.Logger) {
	service := application.NewService(
		supportpg.NewRepository(pool),
		database.NewUnitOfWork(pool),
		outbox.NewWriter(pool),
		outbox.NewAuditWriter(pool),
		clock,
	)
	supporthttp.NewHandlers(service, log).Register(mux)
}
