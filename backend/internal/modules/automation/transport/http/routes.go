package http

import "net/http"

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/automation/rules", h.ListRules)
	mux.HandleFunc("POST /api/v1/automation/rules", h.CreateRule)
	mux.HandleFunc("PUT /api/v1/automation/rules/{id}", h.UpdateRule)
	mux.HandleFunc("POST /api/v1/automation/rules/{id}/toggle", h.ToggleRule)
	mux.HandleFunc("GET /api/v1/automation/executions", h.ListExecutions)
}
