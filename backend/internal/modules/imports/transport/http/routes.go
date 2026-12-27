package http

import "net/http"

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/imports/contacts", h.Create)
	mux.HandleFunc("GET /api/v1/imports", h.List)
	mux.HandleFunc("GET /api/v1/imports/{id}", h.Get)
}
