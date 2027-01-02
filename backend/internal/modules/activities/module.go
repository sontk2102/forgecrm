// Package activities wires the activities module.
package activities

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/activities/application"
	activitiespg "forgecrm/internal/modules/activities/infrastructure/postgres"
	activitieshttp "forgecrm/internal/modules/activities/transport/http"
)

func Register(mux *http.ServeMux, pool *pgxpool.Pool, log *slog.Logger) {
	service := application.NewService(activitiespg.NewRepository(pool))
	activitieshttp.NewHandlers(service, log).Register(mux)
}
