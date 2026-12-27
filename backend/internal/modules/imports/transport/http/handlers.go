// Package http is the REST transport for imports.
package http

import (
	"log/slog"
	"net/http"
	"time"

	"forgecrm/internal/modules/imports/application"
	"forgecrm/internal/modules/imports/domain"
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

type jobResponse struct {
	ID            string     `json:"id"`
	Filename      string     `json:"filename"`
	Status        string     `json:"status"`
	TotalRows     int        `json:"total_rows"`
	SuccessRows   int        `json:"success_rows"`
	DuplicateRows int        `json:"duplicate_rows"`
	ErrorRows     int        `json:"error_rows"`
	CreatedAt     time.Time  `json:"created_at"`
	CompletedAt   *time.Time `json:"completed_at"`
}

func toJobResponse(job domain.Job) jobResponse {
	return jobResponse{
		ID: job.ID, Filename: job.Filename, Status: job.Status,
		TotalRows: job.TotalRows, SuccessRows: job.SuccessRows,
		DuplicateRows: job.DuplicateRows, ErrorRows: job.ErrorRows,
		CreatedAt: job.CreatedAt, CompletedAt: job.CompletedAt,
	}
}

func (h *Handlers) Create(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req struct {
		Filename   string `json:"filename"`
		CSVContent string `json:"csv_content"`
	}
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	job, err := h.service.CreateImport(r.Context(), actor, req.Filename, req.CSVContent)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toJobResponse(job))
}

func (h *Handlers) List(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	result, err := h.service.List(r.Context(), actor, httpserver.PageFromQuery(r))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	items := make([]jobResponse, 0, len(result.Items))
	for _, job := range result.Items {
		items = append(items, toJobResponse(job))
	}
	httpserver.WritePage(w, kernel.PageResult[jobResponse]{
		Items: items, Total: result.Total, Page: result.Page,
	})
}

func (h *Handlers) Get(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	detail, err := h.service.Get(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	type rowResponse struct {
		RowNumber int    `json:"row_number"`
		Status    string `json:"status"`
		Message   string `json:"message"`
	}
	rows := make([]rowResponse, 0, len(detail.Rows))
	for _, row := range detail.Rows {
		rows = append(rows, rowResponse{row.RowNumber, row.Status, row.Message})
	}
	resp := toJobResponse(detail.Job)
	httpserver.WriteData(w, http.StatusOK, map[string]any{
		"id": resp.ID, "filename": resp.Filename, "status": resp.Status,
		"total_rows": resp.TotalRows, "success_rows": resp.SuccessRows,
		"duplicate_rows": resp.DuplicateRows, "error_rows": resp.ErrorRows,
		"created_at": resp.CreatedAt, "completed_at": resp.CompletedAt,
		"rows": rows,
	})
}
