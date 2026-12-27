// Package domain holds identity entities. It imports nothing from HTTP,
// PostgreSQL or any framework.
package domain

import (
	"strings"
	"time"

	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type User struct {
	ID           string
	TenantID     string
	TenantName   string
	Email        string
	PasswordHash string
	FullName     string
	Role         kernel.Role
	Territory    string
	Active       bool
	CreatedAt    time.Time
}

func (u User) Actor() kernel.Actor {
	return kernel.Actor{
		UserID: u.ID, TenantID: u.TenantID, Email: u.Email,
		FullName: u.FullName, Role: u.Role, Territory: u.Territory,
	}
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateCredentialsInput(email, password string) error {
	if !strings.Contains(NormalizeEmail(email), "@") {
		return apperr.Validation("email không hợp lệ")
	}
	if password == "" {
		return apperr.Validation("mật khẩu là bắt buộc")
	}
	return nil
}
