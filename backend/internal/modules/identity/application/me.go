package application

import (
	"context"

	"forgecrm/internal/modules/identity/domain"
	"forgecrm/internal/shared/kernel"
)

type MeQuery struct {
	Actor kernel.Actor
}

// MeHandler is the query side: it re-reads the user so role/tenant changes
// are reflected even with an older token.
type MeHandler struct {
	users UserRepository
}

func NewMeHandler(users UserRepository) *MeHandler { return &MeHandler{users: users} }

func (h *MeHandler) Handle(ctx context.Context, query MeQuery) (domain.User, error) {
	user, err := h.users.FindByID(ctx, query.Actor.TenantID, query.Actor.UserID)
	if err != nil {
		return domain.User{}, err
	}
	user.PasswordHash = ""
	return user, nil
}
