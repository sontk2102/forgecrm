// Package http is the REST transport for identity: parse, call use case,
// map response. No business logic or SQL here.
package http

import (
	"log/slog"
	"net/http"

	"forgecrm/internal/modules/identity/application"
	"forgecrm/internal/modules/identity/domain"
	"forgecrm/internal/platform/httpserver"
)

type Handlers struct {
	login *application.LoginHandler
	me    *application.MeHandler
	log   *slog.Logger
}

func NewHandlers(login *application.LoginHandler, me *application.MeHandler, log *slog.Logger) *Handlers {
	return &Handlers{login: login, me: me, log: log}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID         string `json:"id"`
	TenantID   string `json:"tenant_id"`
	TenantName string `json:"tenant_name"`
	Email      string `json:"email"`
	FullName   string `json:"full_name"`
	Role       string `json:"role"`
	Territory  string `json:"territory"`
}

func toUserResponse(u domain.User) userResponse {
	return userResponse{
		ID: u.ID, TenantID: u.TenantID, TenantName: u.TenantName,
		Email: u.Email, FullName: u.FullName, Role: string(u.Role),
		Territory: u.Territory,
	}
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	result, err := h.login.Handle(r.Context(), application.LoginCommand{
		Email: req.Email, Password: req.Password,
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]any{
		"token": result.Token,
		"user":  toUserResponse(result.User),
	})
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	user, err := h.me.Handle(r.Context(), application.MeQuery{Actor: actor})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toUserResponse(user))
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	// Stateless JWT: the client discards the token.
	httpserver.WriteData(w, http.StatusOK, map[string]bool{"ok": true})
}
