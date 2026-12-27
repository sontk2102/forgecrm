// Package domain holds contact/company entities and their invariants.
package domain

import (
	"strings"
	"time"

	"forgecrm/internal/shared/apperr"
)

type Contact struct {
	ID           string
	TenantID     string
	CompanyID    string
	OwnerID      string
	FirstName    string
	LastName     string
	Email        string
	Phone        string
	Title        string
	Source       string
	Tags         []string
	CustomFields map[string]any
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (c *Contact) Normalize() {
	c.FirstName = strings.TrimSpace(c.FirstName)
	c.LastName = strings.TrimSpace(c.LastName)
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	c.Phone = NormalizePhone(c.Phone)
	c.Title = strings.TrimSpace(c.Title)
	if c.Source == "" {
		c.Source = "manual"
	}
	if c.Tags == nil {
		c.Tags = []string{}
	}
	if c.CustomFields == nil {
		c.CustomFields = map[string]any{}
	}
}

func (c Contact) Validate() error {
	if c.FirstName == "" {
		return apperr.Validation("tên liên hệ là bắt buộc")
	}
	if c.Email != "" && !strings.Contains(c.Email, "@") {
		return apperr.Validation("email liên hệ không hợp lệ")
	}
	if c.Email == "" && c.Phone == "" {
		return apperr.Validation("liên hệ cần email hoặc số điện thoại")
	}
	return nil
}

func (c Contact) FullName() string {
	return strings.TrimSpace(c.FirstName + " " + c.LastName)
}

// NormalizePhone strips separators and folds +84 to 0 so dedupe compares
// canonical numbers.
func NormalizePhone(phone string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(phone) {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if strings.HasPrefix(digits, "84") && len(digits) == 11 {
		digits = "0" + digits[2:]
	}
	return digits
}
