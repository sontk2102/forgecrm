package intake

import (
	"context"
	"fmt"

	"forgecrm/internal/shared/apperr"
)

// DedupeStep rejects a lead whose email/phone already exists as a lead or a
// contact inside the tenant.
type DedupeStep struct {
	Checker DuplicateChecker
}

func (DedupeStep) Name() string { return "dedupe" }

func (s DedupeStep) Process(ctx context.Context, intake *Context) error {
	lead := intake.Lead
	if dup, found, err := s.Checker.FindDuplicateLead(ctx, lead.TenantID, lead.Email, lead.Phone); err != nil {
		return err
	} else if found {
		return apperr.Conflict(fmt.Sprintf("lead đã tồn tại: %s (%s)", dup.FullName(), dup.Email))
	}
	if found, err := s.Checker.FindDuplicateContact(ctx, lead.TenantID, lead.Email, lead.Phone); err != nil {
		return err
	} else if found {
		return apperr.Conflict("email/số điện thoại đã là liên hệ hiện hữu")
	}
	return nil
}
