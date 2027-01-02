// Package imports wires CSV import (API + worker processor).
package imports

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	contactsapp "forgecrm/internal/modules/contacts/application"
	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/imports/application"
	importspg "forgecrm/internal/modules/imports/infrastructure/postgres"
	importshttp "forgecrm/internal/modules/imports/transport/http"
	"forgecrm/internal/platform/outbox"
	"forgecrm/internal/shared/kernel"
)

// contactWriter adapts contacts repositories to the import port.
type contactWriter struct {
	contacts  contactsapp.ContactRepository
	companies contactsapp.CompanyRepository
}

func (w contactWriter) FindDuplicate(ctx context.Context, tenantID, email, phone string) (contactdomain.Contact, bool, error) {
	return w.contacts.FindDuplicate(ctx, tenantID, email, phone, "")
}

func (w contactWriter) Create(ctx context.Context, contact contactdomain.Contact) error {
	return w.contacts.Create(ctx, contact)
}

func (w contactWriter) FindCompanyByName(ctx context.Context, tenantID, name string) (contactdomain.Company, bool, error) {
	return w.companies.FindByName(ctx, tenantID, name)
}

func (w contactWriter) CreateCompany(ctx context.Context, company contactdomain.Company) error {
	return w.companies.Create(ctx, company)
}

type Module struct {
	Service   *application.Service
	Processor *application.Processor
}

func Build(pool *pgxpool.Pool, clock kernel.Clock, log *slog.Logger,
	contacts contactsapp.ContactRepository, companies contactsapp.CompanyRepository) *Module {
	jobs := importspg.NewJobRepository(pool)
	return &Module{
		Service: application.NewService(jobs),
		Processor: application.NewProcessor(jobs,
			contactWriter{contacts: contacts, companies: companies},
			outbox.NewWriter(pool), outbox.NewAuditWriter(pool), clock, log),
	}
}

func (m *Module) Register(mux *http.ServeMux, log *slog.Logger) {
	importshttp.NewHandlers(m.Service, log).Register(mux)
}
