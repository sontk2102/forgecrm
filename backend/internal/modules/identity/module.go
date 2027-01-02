// Package identity wires the identity module (composition root for this
// bounded context). Dependencies arrive as ports from bootstrap.
package identity

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/identity/application"
	identitypg "forgecrm/internal/modules/identity/infrastructure/postgres"
	identityhttp "forgecrm/internal/modules/identity/transport/http"
	"forgecrm/internal/platform/security"
)

type passwordVerifier struct{}

func (passwordVerifier) Check(hash, plain string) bool {
	return security.CheckPassword(hash, plain)
}

func Register(mux *http.ServeMux, pool *pgxpool.Pool, tokens *security.TokenService, log *slog.Logger) {
	users := identitypg.NewUserRepository(pool)
	login := application.NewLoginHandler(users, passwordVerifier{}, tokens)
	me := application.NewMeHandler(users)
	identityhttp.NewHandlers(login, me, log).Register(mux)
}
