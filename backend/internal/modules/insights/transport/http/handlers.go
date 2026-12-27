// Package http is the REST transport for insights.
package http

import (
	"log/slog"
	"net/http"

	"forgecrm/internal/modules/insights/application"
	"forgecrm/internal/platform/httpserver"
)

type Handlers struct {
	service *application.Service
	log     *slog.Logger
}

func NewHandlers(service *application.Service, log *slog.Logger) *Handlers {
	return &Handlers{service: service, log: log}
}

func (h *Handlers) Dashboard(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	dashboard, err := h.service.Dashboard(r.Context(), actor)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, dashboard)
}

func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	results, err := h.service.Search(r.Context(), actor, r.URL.Query().Get("q"))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, results)
}

func (h *Handlers) AuditLogs(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	result, err := h.service.AuditLogs(r.Context(), actor, httpserver.PageFromQuery(r))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WritePage(w, result)
}

func (h *Handlers) Outbox(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	result, err := h.service.Outbox(r.Context(), actor, httpserver.PageFromQuery(r))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WritePage(w, result)
}
