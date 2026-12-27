package pipeline

import (
	"context"

	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/imports/domain"
	"forgecrm/internal/shared/kernel"
)

// NormalizeStep maps CSV fields to a canonical contact entity.
type NormalizeStep struct{}

func (NormalizeStep) Name() string { return "normalize" }

func (NormalizeStep) Process(_ context.Context, row *RowContext) (*domain.RowResult, error) {
	row.Contact = contactdomain.Contact{
		ID: kernel.NewID("ct"), TenantID: row.TenantID, OwnerID: row.OwnerID,
		FirstName: row.Fields["first_name"], LastName: row.Fields["last_name"],
		Email: row.Fields["email"], Phone: row.Fields["phone"],
		Title: row.Fields["title"], Source: "import",
		Tags: []string{"imported"}, CustomFields: map[string]any{},
	}
	row.Contact.Normalize()
	return nil, nil
}
