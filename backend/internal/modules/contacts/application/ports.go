package application

import (
	"context"

	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/shared/kernel"
)

// ContactRepository is the persistence port (Repository pattern). All
// methods are tenant-scoped; cross-tenant ids behave as not found.
type ContactRepository interface {
	Create(ctx context.Context, contact domain.Contact) error
	Update(ctx context.Context, contact domain.Contact) error
	Delete(ctx context.Context, tenantID, id string) error
	GetView(ctx context.Context, tenantID, id string) (ContactView, error)
	ListViews(ctx context.Context, spec domain.ContactSpecification, page kernel.Page) (kernel.PageResult[ContactView], error)
	FindDuplicate(ctx context.Context, tenantID, email, phone, excludeID string) (domain.Contact, bool, error)
}

type CompanyRepository interface {
	Create(ctx context.Context, company domain.Company) error
	Update(ctx context.Context, company domain.Company) error
	Delete(ctx context.Context, tenantID, id string) error
	GetView(ctx context.Context, tenantID, id string) (CompanyView, error)
	ListViews(ctx context.Context, tenantID, ownerScopeID, query string, page kernel.Page) (kernel.PageResult[CompanyView], error)
	FindByName(ctx context.Context, tenantID, name string) (domain.Company, bool, error)
	ListContacts(ctx context.Context, tenantID, companyID string) ([]ContactView, error)
	ListDeals(ctx context.Context, tenantID, companyID string) ([]DealSummary, error)
}

// UnitOfWork is the transaction port implemented by the platform layer.
type UnitOfWork interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
