package http

import "net/http"

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/leads", h.ListLeads)
	mux.HandleFunc("POST /api/v1/leads", h.CreateLead)
	mux.HandleFunc("GET /api/v1/leads/{id}", h.GetLead)
	mux.HandleFunc("PUT /api/v1/leads/{id}", h.UpdateLead)
	mux.HandleFunc("POST /api/v1/leads/{id}/status", h.ChangeLeadStatus)
	mux.HandleFunc("POST /api/v1/leads/{id}/convert", h.ConvertLead)

	mux.HandleFunc("GET /api/v1/deals", h.ListDeals)
	mux.HandleFunc("POST /api/v1/deals", h.CreateDeal)
	mux.HandleFunc("GET /api/v1/deals/{id}", h.GetDeal)
	mux.HandleFunc("PUT /api/v1/deals/{id}", h.UpdateDeal)
	mux.HandleFunc("POST /api/v1/deals/{id}/stage", h.ChangeDealStage)
}
