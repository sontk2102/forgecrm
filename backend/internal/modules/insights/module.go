// Package insights wires the read-side module.
package insights

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/insights/application"
	insightspg "forgecrm/internal/modules/insights/infrastructure/postgres"
	insightshttp "forgecrm/internal/modules/insights/transport/http"
)

func Register(mux *http.ServeMux, pool *pgxpool.Pool, log *slog.Logger) {
	service := application.NewService(insightspg.NewRepository(pool))
	insightshttp.NewHandlers(service, log).Register(mux)
}
