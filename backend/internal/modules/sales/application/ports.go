// Package application contains lead/deal use cases.
package application

import (
	"context"

	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/shared/kernel"
)

type LeadView struct {
	domain.Lead
	AssignedName string
}

type DealView struct {
	domain.Deal
	CompanyName string
	ContactName string
	OwnerName   string
}

type LeadFilter struct {
	TenantID   string
	OwnerScope string // sales: only own leads
	Search     string
	Status     string
	Source     string
	AssignedTo string
}

type DealFilter struct {
	TenantID   string
	OwnerScope string
	Search     string
	Stage      string
	OwnerID    string
}

type LeadRepository interface {
	Create(ctx context.Context, lead domain.Lead) error
	Update(ctx context.Context, lead domain.Lead) error
	Get(ctx context.Context, tenantID, id string) (domain.Lead, error)
	GetView(ctx context.Context, tenantID, id string) (LeadView, error)
	ListViews(ctx context.Context, filter LeadFilter, page kernel.Page) (kernel.PageResult[LeadView], error)
	FindDuplicate(ctx context.Context, tenantID, email, phone, excludeID string) (domain.Lead, bool, error)
	MarkConverted(ctx context.Context, tenantID, leadID, contactID, dealID string) error
}

type DealRepository interface {
	Create(ctx context.Context, deal domain.Deal) error
	Update(ctx context.Context, deal domain.Deal) error
	Get(ctx context.Context, tenantID, id string) (domain.Deal, error)
	GetView(ctx context.Context, tenantID, id string) (DealView, error)
	ListViews(ctx context.Context, filter DealFilter, page kernel.Page) (kernel.PageResult[DealView], error)
}

// AssignmentRepository supplies strategy inputs and tenant configuration.
type AssignmentRepository interface {
	Candidates(ctx context.Context, tenantID string) ([]domain.Candidate, error)
	TenantStrategy(ctx context.Context, tenantID string) (string, error)
}

// ContactDirectory is the cross-module port into contacts, used by lead
// conversion and dedupe. Implemented by the contacts module's repositories.
type ContactDirectory interface {
	FindDuplicateContact(ctx context.Context, tenantID, email, phone string) (contactdomain.Contact, bool, error)
	CreateContact(ctx context.Context, contact contactdomain.Contact) error
	FindCompanyByName(ctx context.Context, tenantID, name string) (contactdomain.Company, bool, error)
	CreateCompany(ctx context.Context, company contactdomain.Company) error
}

type UnitOfWork interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
