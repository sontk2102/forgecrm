package domain

import (
	"strings"
	"time"

	"forgecrm/internal/shared/apperr"
)

type Company struct {
	ID        string
	TenantID  string
	OwnerID   string
	Name      string
	Industry  string
	Website   string
	Phone     string
	Email     string
	Address   string
	City      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (c *Company) Normalize() {
	c.Name = strings.TrimSpace(c.Name)
	c.Industry = strings.TrimSpace(c.Industry)
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	c.Phone = NormalizePhone(c.Phone)
	c.City = strings.TrimSpace(c.City)
}

func (c Company) Validate() error {
	if c.Name == "" {
		return apperr.Validation("tên công ty là bắt buộc")
	}
	if c.Email != "" && !strings.Contains(c.Email, "@") {
		return apperr.Validation("email công ty không hợp lệ")
	}
	return nil
}
