// Package domain holds lead/deal entities, lifecycle state machines and
// assignment strategies. No HTTP or SQL imports.
package domain

import (
	"strings"
	"time"

	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/shared/apperr"
)

type LeadStatus string

const (
	LeadNew         LeadStatus = "new"
	LeadWorking     LeadStatus = "working"
	LeadQualified   LeadStatus = "qualified"
	LeadUnqualified LeadStatus = "unqualified"
	LeadConverted   LeadStatus = "converted"
)

type Lead struct {
	ID                 string
	TenantID           string
	FirstName          string
	LastName           string
	Email              string
	Phone              string
	CompanyName        string
	Source             string
	Status             LeadStatus
	Score              int
	Territory          string
	AssignedTo         string
	ConvertedContactID string
	ConvertedDealID    string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (l *Lead) Normalize() {
	l.FirstName = strings.TrimSpace(l.FirstName)
	l.LastName = strings.TrimSpace(l.LastName)
	l.Email = strings.ToLower(strings.TrimSpace(l.Email))
	l.Phone = domain.NormalizePhone(l.Phone)
	l.CompanyName = strings.TrimSpace(l.CompanyName)
	l.Territory = strings.TrimSpace(l.Territory)
	if l.Source == "" {
		l.Source = "website"
	}
	if l.Status == "" {
		l.Status = LeadNew
	}
}

func (l Lead) Validate() error {
	if l.FirstName == "" {
		return apperr.Validation("tên lead là bắt buộc")
	}
	if l.Email != "" && !strings.Contains(l.Email, "@") {
		return apperr.Validation("email lead không hợp lệ")
	}
	if l.Email == "" && l.Phone == "" {
		return apperr.Validation("lead cần email hoặc số điện thoại")
	}
	if l.Score < 0 || l.Score > 100 {
		return apperr.Validation("điểm lead phải từ 0 đến 100")
	}
	return nil
}

func (l Lead) FullName() string { return strings.TrimSpace(l.FirstName + " " + l.LastName) }
