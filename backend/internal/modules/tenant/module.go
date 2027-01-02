// Package tenant wires tenant settings/team.
package tenant

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/tenant/application"
	tenantpg "forgecrm/internal/modules/tenant/infrastructure/postgres"
	tenanthttp "forgecrm/internal/modules/tenant/transport/http"
)

func Register(mux *http.ServeMux, pool *pgxpool.Pool, log *slog.Logger) {
	service := application.NewService(tenantpg.NewRepository(pool))
	tenanthttp.NewHandlers(service, log).Register(mux)
}
