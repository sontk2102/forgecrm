package http

import "net/http"

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/activities", h.List)
	mux.HandleFunc("POST /api/v1/activities", h.Create)
	mux.HandleFunc("POST /api/v1/activities/{id}/complete", h.Complete)
	mux.HandleFunc("DELETE /api/v1/activities/{id}", h.Delete)
}
