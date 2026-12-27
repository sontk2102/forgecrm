// Package contacts wires the contacts/companies module. It also exposes the
// application service and repositories as ports for other modules (sales
// conversion, imports) without them importing transport or SQL details.
package contacts

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/contacts/application"
	contactspg "forgecrm/internal/modules/contacts/infrastructure/postgres"
	contactshttp "forgecrm/internal/modules/contacts/transport/http"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/platform/observability"
	"forgecrm/internal/platform/outbox"
	sharedapp "forgecrm/internal/shared/application"
	"forgecrm/internal/shared/kernel"
)

// Module bundles the wired pieces other modules may depend on.
type Module struct {
	Service   *application.Service
	Contacts  application.ContactRepository
	Companies application.CompanyRepository
}

func Build(pool *pgxpool.Pool, clock kernel.Clock) *Module {
	contactRepo := contactspg.NewContactRepository(pool)
	companyRepo := contactspg.NewCompanyRepository(pool)
	service := application.NewService(contactRepo, companyRepo,
		database.NewUnitOfWork(pool), outbox.NewWriter(pool),
		outbox.NewAuditWriter(pool), clock)
	return &Module{Service: service, Contacts: contactRepo, Companies: companyRepo}
}

func (m *Module) Register(mux *http.ServeMux, log *slog.Logger, metrics *observability.MemoryMetrics) {
	// Decorator pattern in production wiring: metrics + logging wrap the
	// create-contact command without the use case knowing about either.
	create := sharedapp.HandlerFunc[application.SaveContactCommand, application.ContactView](
		func(ctx context.Context, cmd application.SaveContactCommand) (application.ContactView, error) {
			return m.Service.CreateContact(ctx, cmd)
		})
	decorated := sharedapp.LoggingDecorator[application.SaveContactCommand, application.ContactView]{
		Name: "contact.create", Log: log,
		Inner: sharedapp.MetricsDecorator[application.SaveContactCommand, application.ContactView]{
			Name: "contact.create", Metrics: metrics, Inner: create,
		},
	}
	contactshttp.NewHandlers(m.Service, decorated, log).Register(mux)
}
