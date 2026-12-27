// Package bootstrap is the composition root: manual dependency injection
// wiring platform adapters into modules. No DI framework magic.
package bootstrap

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/automation"
	"forgecrm/internal/modules/contacts"
	"forgecrm/internal/modules/imports"
	"forgecrm/internal/modules/sales"
	"forgecrm/internal/platform/observability"
	"forgecrm/internal/shared/kernel"
)

// Modules holds built module instances shared by API and worker.
type Modules struct {
	Contacts   *contacts.Module
	Sales      *sales.Module
	Automation *automation.Module
	Imports    *imports.Module
	Metrics    *observability.MemoryMetrics
	Clock      kernel.Clock
}

func BuildModules(pool *pgxpool.Pool, log *slog.Logger) *Modules {
	clock := kernel.SystemClock{}
	contactsModule := contacts.Build(pool, clock)
	return &Modules{
		Contacts: contactsModule,
		Sales: sales.Build(pool, clock,
			contactsModule.Contacts, contactsModule.Companies),
		Automation: automation.Build(pool, clock, log),
		Imports: imports.Build(pool, clock, log,
			contactsModule.Contacts, contactsModule.Companies),
		Metrics: observability.NewMemoryMetrics(),
		Clock:   clock,
	}
}
