package http

import (
	"net/http"

	"forgecrm/internal/modules/sales/application"
	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/platform/httpserver"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

func (h *Handlers) ListDeals(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	q := r.URL.Query()
	result, err := h.service.ListDeals(r.Context(), application.ListDealsQuery{
		Actor: actor, Search: q.Get("q"), Stage: q.Get("stage"),
		OwnerID: q.Get("owner_id"), Page: httpserver.PageFromQuery(r),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WritePage(w, mapPage(result, toDealResponse))
}

func (h *Handlers) CreateDeal(w http.ResponseWriter, r *http.Request) {
	actor, deal, ok := h.decodeDeal(w, r, "")
	if !ok {
		return
	}
	view, err := h.service.CreateDeal(r.Context(), application.SaveDealCommand{
		Actor: actor, Deal: deal,
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toDealResponse(view))
}

func (h *Handlers) GetDeal(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.GetDeal(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toDealResponse(view))
}

func (h *Handlers) UpdateDeal(w http.ResponseWriter, r *http.Request) {
	actor, deal, ok := h.decodeDeal(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	view, err := h.service.UpdateDeal(r.Context(), application.SaveDealCommand{
		Actor: actor, Deal: deal,
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toDealResponse(view))
}

func (h *Handlers) ChangeDealStage(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req struct {
		Stage      string `json:"stage"`
		LostReason string `json:"lost_reason"`
	}
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.ChangeDealStage(r.Context(), actor,
		r.PathValue("id"), domain.DealStage(req.Stage), req.LostReason)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toDealResponse(view))
}

func (h *Handlers) decodeDeal(w http.ResponseWriter, r *http.Request, id string) (kernel.Actor, domain.Deal, bool) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, domain.Deal{}, false
	}
	var req dealRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, domain.Deal{}, false
	}
	deal, err := req.toDomain(id)
	if err != nil {
		httpserver.WriteError(w, r, h.log, apperr.Validation("expected_close_date phải dạng YYYY-MM-DD"))
		return actor, domain.Deal{}, false
	}
	return actor, deal, true
}
