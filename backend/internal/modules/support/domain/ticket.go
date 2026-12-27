// Package domain holds the support ticket entity and its SLA policy.
package domain

import (
	"strings"
	"time"

	"forgecrm/internal/shared/apperr"
)

type Status string

const (
	StatusNew      Status = "new"
	StatusOpen     Status = "open"
	StatusPending  Status = "pending"
	StatusResolved Status = "resolved"
	StatusClosed   Status = "closed"
)

type Ticket struct {
	ID          string
	TenantID    string
	ContactID   string
	CompanyID   string
	Subject     string
	Description string
	Priority    string
	Status      Status
	AssigneeID  string
	SLADueAt    *time.Time
	ResolvedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// SLADuration maps priority to first-resolution target.
func SLADuration(priority string) time.Duration {
	switch priority {
	case "urgent":
		return 4 * time.Hour
	case "high":
		return 8 * time.Hour
	case "medium":
		return 24 * time.Hour
	default:
		return 72 * time.Hour
	}
}

func (t *Ticket) Normalize(now time.Time) {
	t.Subject = strings.TrimSpace(t.Subject)
	t.Description = strings.TrimSpace(t.Description)
	if t.Priority == "" {
		t.Priority = "medium"
	}
	if t.Status == "" {
		t.Status = StatusNew
	}
	if t.SLADueAt == nil {
		due := now.Add(SLADuration(t.Priority))
		t.SLADueAt = &due
	}
}

func (t Ticket) Validate() error {
	if t.Subject == "" {
		return apperr.Validation("tiêu đề ticket là bắt buộc")
	}
	switch t.Priority {
	case "low", "medium", "high", "urgent":
	default:
		return apperr.Validation("mức ưu tiên không hợp lệ")
	}
	return nil
}

// Overdue reports whether an unresolved ticket has breached its SLA.
func (t Ticket) Overdue(now time.Time) bool {
	if t.Status == StatusResolved || t.Status == StatusClosed {
		return false
	}
	return t.SLADueAt != nil && now.After(*t.SLADueAt)
}
