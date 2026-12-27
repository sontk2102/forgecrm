// Package http is the REST transport for activities.
package http

import (
	"log/slog"
	"net/http"
	"time"

	"forgecrm/internal/modules/activities/application"
	"forgecrm/internal/modules/activities/domain"
	"forgecrm/internal/platform/httpserver"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type Handlers struct {
	service *application.Service
	log     *slog.Logger
}

func NewHandlers(service *application.Service, log *slog.Logger) *Handlers {
	return &Handlers{service: service, log: log}
}

type activityRequest struct {
	Type        string     `json:"type"`
	Subject     string     `json:"subject"`
	Body        string     `json:"body"`
	RelatedType string     `json:"related_type"`
	RelatedID   string     `json:"related_id"`
	DueAt       *time.Time `json:"due_at"`
}

type activityResponse struct {
	ID           string     `json:"id"`
	Type         string     `json:"type"`
	Subject      string     `json:"subject"`
	Body         string     `json:"body"`
	RelatedType  string     `json:"related_type"`
	RelatedID    string     `json:"related_id"`
	RelatedLabel string     `json:"related_label"`
	OwnerID      string     `json:"owner_id"`
	OwnerName    string     `json:"owner_name"`
	DueAt        *time.Time `json:"due_at"`
	CompletedAt  *time.Time `json:"completed_at"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
}

func toResponse(v application.ActivityView) activityResponse {
	return activityResponse{
		ID: v.ID, Type: v.Type, Subject: v.Subject, Body: v.Body,
		RelatedType: v.RelatedType, RelatedID: v.RelatedID,
		RelatedLabel: v.RelatedLabel, OwnerID: v.OwnerID, OwnerName: v.OwnerName,
		DueAt: v.DueAt, CompletedAt: v.CompletedAt, Status: v.Status,
		CreatedAt: v.CreatedAt,
	}
}

func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	q := r.URL.Query()
	result, err := h.service.List(r.Context(), application.ListQuery{
		Actor: actor, RelatedType: q.Get("related_type"), RelatedID: q.Get("related_id"),
		Type: q.Get("type"), Status: q.Get("status"), Mine: q.Get("mine") == "true",
		Page: httpserver.PageFromQuery(r),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	items := make([]activityResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, toResponse(item))
	}
	httpserver.WritePage(w, kernel.PageResult[activityResponse]{
		Items: items, Total: result.Total, Page: result.Page,
	})
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req activityRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.Create(r.Context(), actor, domain.Activity{
		Type: req.Type, Subject: req.Subject, Body: req.Body,
		RelatedType: req.RelatedType, RelatedID: req.RelatedID, DueAt: req.DueAt,
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toResponse(view))
}

func (h *Handlers) Complete(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	if err := h.service.Complete(r.Context(), actor, r.PathValue("id")); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	if err := h.service.Delete(r.Context(), actor, r.PathValue("id")); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]bool{"ok": true})
}

var _ = apperr.Validation
