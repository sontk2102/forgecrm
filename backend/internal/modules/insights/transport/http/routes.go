package http

import "net/http"

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/dashboard", h.Dashboard)
	mux.HandleFunc("GET /api/v1/search", h.Search)
	mux.HandleFunc("GET /api/v1/audit-logs", h.AuditLogs)
	mux.HandleFunc("GET /api/v1/outbox", h.Outbox)
}
