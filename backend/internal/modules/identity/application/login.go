package application

import (
	"context"

	"forgecrm/internal/modules/identity/domain"
	"forgecrm/internal/shared/apperr"
)

type LoginCommand struct {
	Email    string
	Password string
}

type LoginResult struct {
	Token string
	User  domain.User
}

// LoginHandler is a CQRS-lite command handler.
type LoginHandler struct {
	users     UserRepository
	passwords PasswordVerifier
	tokens    TokenIssuer
}

func NewLoginHandler(users UserRepository, passwords PasswordVerifier, tokens TokenIssuer) *LoginHandler {
	return &LoginHandler{users: users, passwords: passwords, tokens: tokens}
}

func (h *LoginHandler) Handle(ctx context.Context, cmd LoginCommand) (LoginResult, error) {
	if err := domain.ValidateCredentialsInput(cmd.Email, cmd.Password); err != nil {
		return LoginResult{}, err
	}
	user, err := h.users.FindByEmail(ctx, domain.NormalizeEmail(cmd.Email))
	if err != nil {
		// Same message for unknown email and wrong password: no user enumeration.
		return LoginResult{}, apperr.Unauthorized("email hoặc mật khẩu không đúng")
	}
	if !user.Active || !h.passwords.Check(user.PasswordHash, cmd.Password) {
		return LoginResult{}, apperr.Unauthorized("email hoặc mật khẩu không đúng")
	}
	token, err := h.tokens.Issue(user.Actor())
	if err != nil {
		return LoginResult{}, apperr.Internal("không tạo được phiên đăng nhập", err)
	}
	user.PasswordHash = ""
	return LoginResult{Token: token, User: user}, nil
}
