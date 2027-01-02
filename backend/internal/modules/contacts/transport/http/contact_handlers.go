package http

import (
	"context"
	"log/slog"
	"net/http"

	"forgecrm/internal/modules/contacts/application"
	"forgecrm/internal/platform/httpserver"
	sharedapp "forgecrm/internal/shared/application"
	"forgecrm/internal/shared/kernel"
)

type Handlers struct {
	service       *application.Service
	createContact sharedapp.CommandHandler[application.SaveContactCommand, application.ContactView]
	log           *slog.Logger
}

func NewHandlers(service *application.Service,
	createContact sharedapp.CommandHandler[application.SaveContactCommand, application.ContactView],
	log *slog.Logger) *Handlers {
	return &Handlers{service: service, createContact: createContact, log: log}
}

func (h *Handlers) ListContacts(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	q := r.URL.Query()
	result, err := h.service.ListContacts(r.Context(), application.ListContactsQuery{
		Actor: actor, Search: q.Get("q"), CompanyID: q.Get("company_id"),
		OwnerID: q.Get("owner_id"), Tag: q.Get("tag"),
		Page: httpserver.PageFromQuery(r),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WritePage(w, mapPage(result, toContactResponse))
}

func (h *Handlers) CreateContact(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decodeContact(w, r)
	if !ok {
		return
	}
	view, err := h.createContact.Handle(r.Context(), application.SaveContactCommand{
		Actor: actor, Contact: req.toDomain(""),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toContactResponse(view))
}

func (h *Handlers) GetContact(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	view, err := h.service.GetContact(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toContactResponse(view))
}

func (h *Handlers) UpdateContact(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decodeContact(w, r)
	if !ok {
		return
	}
	view, err := h.service.UpdateContact(r.Context(), application.SaveContactCommand{
		Actor: actor, Contact: req.toDomain(r.PathValue("id")),
	})
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toContactResponse(view))
}

func (h *Handlers) DeleteContact(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	if err := h.service.DeleteContact(r.Context(), actor, r.PathValue("id")); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handlers) decodeContact(w http.ResponseWriter, r *http.Request) (kernel.Actor, contactRequest, bool) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, contactRequest{}, false
	}
	var req contactRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, req, false
	}
	return actor, req, true
}

func mapPage[T any, R any](result kernel.PageResult[T], mapFn func(T) R) kernel.PageResult[R] {
	items := make([]R, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, mapFn(item))
	}
	return kernel.PageResult[R]{Items: items, Total: result.Total, Page: result.Page}
}

var _ = context.Background
