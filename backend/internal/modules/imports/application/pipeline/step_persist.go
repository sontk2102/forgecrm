package pipeline

import (
	"context"

	"forgecrm/internal/modules/imports/domain"
)

// PersistStep writes the contact. Unique indexes backstop the dedupe step
// under concurrency.
type PersistStep struct{ Store ContactStore }

func (PersistStep) Name() string { return "persist" }

func (s PersistStep) Process(ctx context.Context, row *RowContext) (*domain.RowResult, error) {
	if err := row.Contact.Validate(); err != nil {
		return &domain.RowResult{Status: "error", Message: err.Error()}, nil
	}
	if err := s.Store.Create(ctx, row.Contact); err != nil {
		return nil, err
	}
	return nil, nil
}
