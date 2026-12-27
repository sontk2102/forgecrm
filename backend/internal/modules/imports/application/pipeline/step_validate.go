package pipeline

import (
	"context"
	"strings"

	"forgecrm/internal/modules/imports/domain"
)

// ValidateStep checks required columns before any database work.
type ValidateStep struct{}

func (ValidateStep) Name() string { return "validate" }

func (ValidateStep) Process(_ context.Context, row *RowContext) (*domain.RowResult, error) {
	if strings.TrimSpace(row.Fields["first_name"]) == "" {
		return &domain.RowResult{Status: "error", Message: "thiếu first_name"}, nil
	}
	email := strings.TrimSpace(row.Fields["email"])
	phone := strings.TrimSpace(row.Fields["phone"])
	if email == "" && phone == "" {
		return &domain.RowResult{Status: "error", Message: "thiếu email và phone"}, nil
	}
	if email != "" && !strings.Contains(email, "@") {
		return &domain.RowResult{Status: "error", Message: "email không hợp lệ: " + email}, nil
	}
	return nil, nil
}
