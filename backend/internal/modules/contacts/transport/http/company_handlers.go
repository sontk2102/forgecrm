package http

import (
	"net/http"

	"forgecrm/internal/modules/contacts/application"
	"forgecrm/internal/platform/httpserver"
)

func (h *Handlers) ListCompanies(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	result, err := h.service.ListCompanies(r.Context(), actor,
		r.URL.Query().Get("q"), httpserver.PageFromQuery(r))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WritePage(w, mapPage(result, toCompanyResponse))
}

func (h *Handlers) CreateCompany(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req companyRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.CreateCompany(r.Context(), application.SaveCompanyCommand{
		Actor: actor, Company: req.toDomain(""),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toCompanyResponse(view))
}

func (h *Handlers) GetCompany(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	detail, err := h.service.GetCompany(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	contacts := make([]contactResponse, 0, len(detail.Contacts))
	for _, c := range detail.Contacts {
		contacts = append(contacts, toContactResponse(c))
	}
	type dealSummary struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Stage     string `json:"stage"`
		Value     int64  `json:"value"`
		OwnerName string `json:"owner_name"`
	}
	deals := make([]dealSummary, 0, len(detail.Deals))
	for _, d := range detail.Deals {
		deals = append(deals, dealSummary{d.ID, d.Title, d.Stage, d.Value, d.OwnerName})
	}
	httpserver.WriteData(w, http.StatusOK, map[string]any{
		"company": toCompanyResponse(detail.CompanyView),
		// Flattened fields for clients that read the company directly.
		"id": detail.ID, "name": detail.Name, "industry": detail.Industry,
		"website": detail.Website, "phone": detail.Phone, "email": detail.Email,
		"address": detail.Address, "city": detail.City,
		"owner_id": detail.OwnerID, "owner_name": detail.OwnerName,
		"contact_count": detail.ContactCount, "deal_count": detail.DealCount,
		"created_at": detail.CreatedAt,
		"contacts":   contacts, "deals": deals,
	})
}

func (h *Handlers) UpdateCompany(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req companyRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.UpdateCompany(r.Context(), application.SaveCompanyCommand{
		Actor: actor, Company: req.toDomain(r.PathValue("id")),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toCompanyResponse(view))
}

func (h *Handlers) DeleteCompany(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	if err := h.service.DeleteCompany(r.Context(), actor, r.PathValue("id")); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]bool{"ok": true})
}
