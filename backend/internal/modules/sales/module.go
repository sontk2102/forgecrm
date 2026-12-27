// Package sales wires the leads/deals module. The contacts module is
// injected through the ContactDirectory port adapter below.
package sales

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	contactsapp "forgecrm/internal/modules/contacts/application"
	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/sales/application"
	salespg "forgecrm/internal/modules/sales/infrastructure/postgres"
	saleshttp "forgecrm/internal/modules/sales/transport/http"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/platform/outbox"
	"forgecrm/internal/shared/kernel"
)

// contactDirectory adapts contacts repositories to the sales port.
type contactDirectory struct {
	contacts  contactsapp.ContactRepository
	companies contactsapp.CompanyRepository
}

func (d contactDirectory) FindDuplicateContact(ctx context.Context, tenantID, email, phone string) (contactdomain.Contact, bool, error) {
	return d.contacts.FindDuplicate(ctx, tenantID, email, phone, "")
}

func (d contactDirectory) CreateContact(ctx context.Context, contact contactdomain.Contact) error {
	return d.contacts.Create(ctx, contact)
}

func (d contactDirectory) FindCompanyByName(ctx context.Context, tenantID, name string) (contactdomain.Company, bool, error) {
	return d.companies.FindByName(ctx, tenantID, name)
}

func (d contactDirectory) CreateCompany(ctx context.Context, company contactdomain.Company) error {
	return d.companies.Create(ctx, company)
}

type Module struct {
	Service *application.Service
}

func Build(pool *pgxpool.Pool, clock kernel.Clock,
	contacts contactsapp.ContactRepository, companies contactsapp.CompanyRepository) *Module {
	service := application.NewService(
		salespg.NewLeadRepository(pool),
		salespg.NewDealRepository(pool),
		salespg.NewAssignmentRepository(pool),
		contactDirectory{contacts: contacts, companies: companies},
		database.NewUnitOfWork(pool),
		outbox.NewWriter(pool),
		outbox.NewAuditWriter(pool),
		clock,
	)
	return &Module{Service: service}
}

func (m *Module) Register(mux *http.ServeMux, log *slog.Logger) {
	saleshttp.NewHandlers(m.Service, log).Register(mux)
}
