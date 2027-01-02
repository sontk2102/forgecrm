// Package application contains identity use cases. It depends on ports
// (interfaces), never on PostgreSQL or HTTP types.
package application

import (
	"context"

	"forgecrm/internal/modules/identity/domain"
	"forgecrm/internal/shared/kernel"
)

// UserRepository is the persistence port implemented by the postgres adapter.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindByID(ctx context.Context, tenantID, userID string) (domain.User, error)
}

// PasswordVerifier and TokenIssuer are ports so use cases stay testable.
type PasswordVerifier interface {
	Check(hash, plain string) bool
}

type TokenIssuer interface {
	Issue(actor kernel.Actor) (string, error)
}
