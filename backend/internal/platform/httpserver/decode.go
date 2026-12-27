package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

// DecodeJSON parses a request body with a size cap and unknown-field
// rejection so clients get immediate feedback on typos.
func DecodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return apperr.Validation("invalid JSON body: " + err.Error())
	}
	return nil
}

// PageFromQuery normalizes ?page=&page_size= into a clamped Page.
func PageFromQuery(r *http.Request) kernel.Page {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	return kernel.NewPage(page, size)
}

// RequireActor extracts the authenticated actor or returns 401.
func RequireActor(r *http.Request) (kernel.Actor, error) {
	actor, ok := kernel.ActorFromContext(r.Context())
	if !ok {
		return kernel.Actor{}, apperr.Unauthorized("authentication required")
	}
	return actor, nil
}
