package http

import "net/http"

func (h *Handlers) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/contacts", h.ListContacts)
	mux.HandleFunc("POST /api/v1/contacts", h.CreateContact)
	mux.HandleFunc("GET /api/v1/contacts/{id}", h.GetContact)
	mux.HandleFunc("PUT /api/v1/contacts/{id}", h.UpdateContact)
	mux.HandleFunc("DELETE /api/v1/contacts/{id}", h.DeleteContact)

	mux.HandleFunc("GET /api/v1/companies", h.ListCompanies)
	mux.HandleFunc("POST /api/v1/companies", h.CreateCompany)
	mux.HandleFunc("GET /api/v1/companies/{id}", h.GetCompany)
	mux.HandleFunc("PUT /api/v1/companies/{id}", h.UpdateCompany)
	mux.HandleFunc("DELETE /api/v1/companies/{id}", h.DeleteCompany)
}
