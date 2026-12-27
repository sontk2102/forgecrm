package pipeline

import (
	"context"
	"strings"

	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/imports/domain"
	"forgecrm/internal/shared/kernel"
)

// EnrichStep resolves (or creates) the company named in the CSV row.
type EnrichStep struct{ Store ContactStore }

func (EnrichStep) Name() string { return "enrich" }

func (s EnrichStep) Process(ctx context.Context, row *RowContext) (*domain.RowResult, error) {
	companyName := strings.TrimSpace(row.Fields["company_name"])
	if companyName == "" {
		return nil, nil
	}
	existing, found, err := s.Store.FindCompanyByName(ctx, row.TenantID, companyName)
	if err != nil {
		return nil, err
	}
	if found {
		row.Contact.CompanyID = existing.ID
		return nil, nil
	}
	company := contactdomain.Company{
		ID: kernel.NewID("co"), TenantID: row.TenantID,
		OwnerID: row.OwnerID, Name: companyName,
	}
	company.Normalize()
	if err := s.Store.CreateCompany(ctx, company); err != nil {
		return nil, err
	}
	row.Contact.CompanyID = company.ID
	return nil, nil
}
