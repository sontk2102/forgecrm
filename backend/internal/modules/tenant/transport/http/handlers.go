// Package http is the REST transport for tenant settings/team.
package http

import (
	"log/slog"
	"net/http"

	"forgecrm/internal/modules/tenant/application"
	"forgecrm/internal/platform/httpserver"
)

type Handlers struct {
	service *application.Service
	log     *slog.Logger
}

func NewHandlers(service *application.Service, log *slog.Logger) *Handlers {
	return &Handlers{service: service, log: log}
}

func (h *Handlers) Settings(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	settings, err := h.service.Settings(r.Context(), actor)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, settings)
}

func (h *Handlers) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req struct {
		AssignmentStrategy string `json:"assignment_strategy"`
	}
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	settings, err := h.service.UpdateSettings(r.Context(), actor, req.AssignmentStrategy)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, settings)
}

func (h *Handlers) Team(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	team, err := h.service.Team(r.Context(), actor)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, team)
}
