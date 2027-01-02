// Package http is the REST transport for tickets.
package http

import (
	"log/slog"
	"net/http"
	"time"

	"forgecrm/internal/modules/support/application"
	"forgecrm/internal/modules/support/domain"
	"forgecrm/internal/platform/httpserver"
	"forgecrm/internal/shared/kernel"
)

type Handlers struct {
	service *application.Service
	log     *slog.Logger
}

func NewHandlers(service *application.Service, log *slog.Logger) *Handlers {
	return &Handlers{service: service, log: log}
}

type ticketRequest struct {
	Subject     string `json:"subject"`
	Description string `json:"description"`
	ContactID   string `json:"contact_id"`
	CompanyID   string `json:"company_id"`
	Priority    string `json:"priority"`
	AssigneeID  string `json:"assignee_id"`
}

func (r ticketRequest) toDomain(id string) domain.Ticket {
	return domain.Ticket{
		ID: id, Subject: r.Subject, Description: r.Description,
		ContactID: r.ContactID, CompanyID: r.CompanyID,
		Priority: r.Priority, AssigneeID: r.AssigneeID,
	}
}

type ticketResponse struct {
	ID           string     `json:"id"`
	Subject      string     `json:"subject"`
	Description  string     `json:"description"`
	ContactID    string     `json:"contact_id"`
	ContactName  string     `json:"contact_name"`
	CompanyID    string     `json:"company_id"`
	Priority     string     `json:"priority"`
	Status       string     `json:"status"`
	AssigneeID   string     `json:"assignee_id"`
	AssigneeName string     `json:"assignee_name"`
	SLADueAt     *time.Time `json:"sla_due_at"`
	Overdue      bool       `json:"overdue"`
	CreatedAt    time.Time  `json:"created_at"`
}

func toResponse(v application.TicketView) ticketResponse {
	return ticketResponse{
		ID: v.ID, Subject: v.Subject, Description: v.Description,
		ContactID: v.ContactID, ContactName: v.ContactName, CompanyID: v.CompanyID,
		Priority: v.Priority, Status: string(v.Status),
		AssigneeID: v.AssigneeID, AssigneeName: v.AssigneeName,
		SLADueAt: v.SLADueAt, Overdue: v.Overdue, CreatedAt: v.CreatedAt,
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
		Actor: actor, Search: q.Get("q"), Status: q.Get("status"),
		Priority: q.Get("priority"), AssigneeID: q.Get("assignee_id"),
		Page: httpserver.PageFromQuery(r),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	items := make([]ticketResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, toResponse(item))
	}
	httpserver.WritePage(w, kernel.PageResult[ticketResponse]{
		Items: items, Total: result.Total, Page: result.Page,
	})
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decode(w, r)
	if !ok {
		return
	}
	view, err := h.service.Create(r.Context(), actor, req.toDomain(""))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toResponse(view))
}

func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toResponse(view))
}

func (h *Handlers) Update(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decode(w, r)
	if !ok {
		return
	}
	view, err := h.service.Update(r.Context(), actor, req.toDomain(r.PathValue("id")))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toResponse(view))
}

func (h *Handlers) ChangeStatus(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.ChangeStatus(r.Context(), actor,
		r.PathValue("id"), domain.Status(req.Status))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toResponse(view))
}

func (h *Handlers) decode(w http.ResponseWriter, r *http.Request) (kernel.Actor, ticketRequest, bool) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, ticketRequest{}, false
	}
	var req ticketRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, req, false
	}
	return actor, req, true
}
