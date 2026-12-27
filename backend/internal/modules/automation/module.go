// Package automation wires rule management (API) and the event engine
// (worker) from the same repositories.
package automation

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/automation/application"
	automationpg "forgecrm/internal/modules/automation/infrastructure/postgres"
	automationhttp "forgecrm/internal/modules/automation/transport/http"
	"forgecrm/internal/shared/kernel"
)

type Module struct {
	Service *application.Service
	Engine  *application.Engine
	Effects *automationpg.ActionEffects
}

func Build(pool *pgxpool.Pool, clock kernel.Clock, log *slog.Logger) *Module {
	rules := automationpg.NewRuleRepository(pool)
	executions := automationpg.NewExecutionRepository(pool)
	effects := automationpg.NewActionEffects(pool, clock)
	return &Module{
		Service: application.NewService(rules, executions),
		Engine:  application.NewEngine(rules, executions, effects, log),
		Effects: effects,
	}
}

func (m *Module) Register(mux *http.ServeMux, log *slog.Logger) {
	automationhttp.NewHandlers(m.Service, log).Register(mux)
}
