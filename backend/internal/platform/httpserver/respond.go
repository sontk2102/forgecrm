// Package httpserver contains transport plumbing only: JSON envelopes,
// middleware and the HTTP server lifecycle. No business logic lives here.
package httpserver

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type envelope struct {
	Data  any       `json:"data,omitempty"`
	Meta  *pageMeta `json:"meta,omitempty"`
	Error *apiError `json:"error,omitempty"`
}

type pageMeta struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

type apiError struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

func WriteData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, envelope{Data: data})
}

func WritePage[T any](w http.ResponseWriter, result kernel.PageResult[T]) {
	items := result.Items
	if items == nil {
		items = []T{}
	}
	writeJSON(w, http.StatusOK, envelope{
		Data: items,
		Meta: &pageMeta{Page: result.Page.Number, PageSize: result.Page.Size, Total: result.Total},
	})
}

func WriteError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		appErr = apperr.Internal("internal server error", err)
	}
	status := statusForKind(appErr.Kind)
	if status >= 500 {
		log.ErrorContext(r.Context(), "request failed",
			"request_id", RequestID(r.Context()), "error", err.Error())
	}
	writeJSON(w, status, envelope{Error: &apiError{
		Code: string(appErr.Kind), Message: appErr.Message,
		RequestID: RequestID(r.Context()),
	}})
}

func statusForKind(kind apperr.Kind) int {
	switch kind {
	case apperr.KindValidation:
		return http.StatusBadRequest
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, payload envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
