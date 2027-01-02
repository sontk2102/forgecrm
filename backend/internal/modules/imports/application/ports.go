// Package application contains CSV import use cases and the row pipeline.
package application

import (
	"context"

	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/imports/domain"
	"forgecrm/internal/shared/kernel"
)

type JobRepository interface {
	Create(ctx context.Context, job domain.Job) error
	Get(ctx context.Context, tenantID, id string) (domain.Job, error)
	List(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.Job], error)
	ListRows(ctx context.Context, jobID string) ([]domain.RowResult, error)
	ClaimNext(ctx context.Context) (domain.Job, bool, error)
	SaveProgress(ctx context.Context, job domain.Job) error
	SaveRow(ctx context.Context, jobID string, row domain.RowResult) error
	Complete(ctx context.Context, job domain.Job) error
	Fail(ctx context.Context, jobID string) error
}

// ContactWriter is the cross-module port into contacts.
type ContactWriter interface {
	FindDuplicate(ctx context.Context, tenantID, email, phone string) (contactdomain.Contact, bool, error)
	Create(ctx context.Context, contact contactdomain.Contact) error
	FindCompanyByName(ctx context.Context, tenantID, name string) (contactdomain.Company, bool, error)
	CreateCompany(ctx context.Context, company contactdomain.Company) error
}
