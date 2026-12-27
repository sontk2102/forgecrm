package http

import "net/http"

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/tickets", h.List)
	mux.HandleFunc("POST /api/v1/tickets", h.Create)
	mux.HandleFunc("GET /api/v1/tickets/{id}", h.Get)
	mux.HandleFunc("PUT /api/v1/tickets/{id}", h.Update)
	mux.HandleFunc("POST /api/v1/tickets/{id}/status", h.ChangeStatus)
}
