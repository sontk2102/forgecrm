package http

import (
	"log/slog"
	"net/http"

	"forgecrm/internal/modules/sales/application"
	"forgecrm/internal/modules/sales/domain"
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

func (h *Handlers) ListLeads(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	q := r.URL.Query()
	result, err := h.service.ListLeads(r.Context(), application.ListLeadsQuery{
		Actor: actor, Search: q.Get("q"), Status: q.Get("status"),
		Source: q.Get("source"), AssignedTo: q.Get("assigned_to"),
		Page: httpserver.PageFromQuery(r),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WritePage(w, mapPage(result, toLeadResponse))
}

func (h *Handlers) CreateLead(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decodeLead(w, r)
	if !ok {
		return
	}
	view, err := h.service.CreateLead(r.Context(), application.CreateLeadCommand{
		Actor: actor, Lead: req.toDomain(""), AssignmentStrategy: req.AssignmentStrategy,
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toLeadResponse(view))
}

func (h *Handlers) GetLead(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.GetLead(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toLeadResponse(view))
}

func (h *Handlers) UpdateLead(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decodeLead(w, r)
	if !ok {
		return
	}
	view, err := h.service.UpdateLead(r.Context(), application.UpdateLeadCommand{
		Actor: actor, Lead: req.toDomain(r.PathValue("id")),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toLeadResponse(view))
}

func (h *Handlers) ChangeLeadStatus(w http.ResponseWriter, r *http.Request) {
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
	view, err := h.service.ChangeLeadStatus(r.Context(), actor,
		r.PathValue("id"), domain.LeadStatus(req.Status))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toLeadResponse(view))
}

func (h *Handlers) ConvertLead(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req struct {
		DealTitle string `json:"deal_title"`
		DealValue int64  `json:"deal_value"`
	}
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	result, err := h.service.ConvertLead(r.Context(), application.ConvertLeadCommand{
		Actor: actor, LeadID: r.PathValue("id"),
		DealTitle: req.DealTitle, DealValue: req.DealValue,
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]string{
		"contact_id": result.ContactID, "company_id": result.CompanyID,
		"deal_id": result.DealID,
	})
}

func (h *Handlers) decodeLead(w http.ResponseWriter, r *http.Request) (kernel.Actor, leadRequest, bool) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, leadRequest{}, false
	}
	var req leadRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, req, false
	}
	return actor, req, true
}

func mapPage[T any, R any](result kernel.PageResult[T], mapFn func(T) R) kernel.PageResult[R] {
	items := make([]R, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, mapFn(item))
	}
	return kernel.PageResult[R]{Items: items, Total: result.Total, Page: result.Page}
}

var _ = apperr.Validation
