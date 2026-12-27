package pipeline

import (
	"context"
	"fmt"

	"forgecrm/internal/modules/imports/domain"
)

// DedupeStep makes re-running an import safe: existing email/phone rows are
// reported as duplicates instead of creating copies.
type DedupeStep struct{ Store ContactStore }

func (DedupeStep) Name() string { return "dedupe" }

func (s DedupeStep) Process(ctx context.Context, row *RowContext) (*domain.RowResult, error) {
	dup, found, err := s.Store.FindDuplicate(ctx, row.TenantID, row.Contact.Email, row.Contact.Phone)
	if err != nil {
		return nil, err
	}
	if found {
		return &domain.RowResult{
			Status:  "duplicate",
			Message: fmt.Sprintf("trùng với liên hệ %s (%s)", dup.FullName(), dup.Email),
		}, nil
	}
	return nil, nil
}
