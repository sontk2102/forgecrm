// Package pipeline is the import Chain of Responsibility: each CSV row
// flows through validate -> normalize -> dedupe -> enrich -> persist steps,
// each in its own file. A step returns a RowResult to stop the chain for
// that row (duplicate/error) without failing the whole job.
package pipeline

import (
	"context"

	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/imports/domain"
)

// RowContext carries one CSV row through the chain.
type RowContext struct {
	TenantID  string
	OwnerID   string
	RowNumber int
	Fields    map[string]string
	Contact   contactdomain.Contact
	CompanyID string
}

// Step processes a row. Returning a non-nil result ends the chain with that
// outcome; returning an error fails the job (infrastructure problem).
type Step interface {
	Name() string
	Process(ctx context.Context, row *RowContext) (*domain.RowResult, error)
}

type Pipeline struct{ steps []Step }

func New(steps ...Step) *Pipeline { return &Pipeline{steps: steps} }

func (p *Pipeline) Run(ctx context.Context, row *RowContext) (domain.RowResult, error) {
	for _, step := range p.steps {
		result, err := step.Process(ctx, row)
		if err != nil {
			return domain.RowResult{}, err
		}
		if result != nil {
			result.RowNumber = row.RowNumber
			return *result, nil
		}
	}
	return domain.RowResult{
		RowNumber: row.RowNumber, Status: "success",
		Message: "đã tạo liên hệ " + row.Contact.FullName(),
	}, nil
}

// ContactStore is the port steps use to check and persist contacts.
type ContactStore interface {
	FindDuplicate(ctx context.Context, tenantID, email, phone string) (contactdomain.Contact, bool, error)
	Create(ctx context.Context, contact contactdomain.Contact) error
	FindCompanyByName(ctx context.Context, tenantID, name string) (contactdomain.Company, bool, error)
	CreateCompany(ctx context.Context, company contactdomain.Company) error
}
