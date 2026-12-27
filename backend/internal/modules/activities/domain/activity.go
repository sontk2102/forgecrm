// Package domain holds the activity/timeline entity.
package domain

import (
	"strings"
	"time"

	"forgecrm/internal/shared/apperr"
)

type Activity struct {
	ID          string
	TenantID    string
	Type        string
	Subject     string
	Body        string
	RelatedType string
	RelatedID   string
	OwnerID     string
	DueAt       *time.Time
	CompletedAt *time.Time
	Status      string
	CreatedAt   time.Time
}

var validTypes = map[string]bool{
	"task": true, "call": true, "meeting": true, "note": true, "email": true,
}

var validRelated = map[string]bool{
	"contact": true, "company": true, "lead": true,
	"deal": true, "ticket": true, "none": true,
}

func (a *Activity) Normalize() {
	a.Subject = strings.TrimSpace(a.Subject)
	a.Body = strings.TrimSpace(a.Body)
	if a.Type == "" {
		a.Type = "task"
	}
	if a.RelatedType == "" {
		a.RelatedType = "none"
	}
	if a.Status == "" {
		a.Status = "open"
	}
}

func (a Activity) Validate() error {
	if a.Subject == "" {
		return apperr.Validation("tiêu đề hoạt động là bắt buộc")
	}
	if !validTypes[a.Type] {
		return apperr.Validation("loại hoạt động không hợp lệ")
	}
	if !validRelated[a.RelatedType] {
		return apperr.Validation("loại đối tượng liên quan không hợp lệ")
	}
	return nil
}
