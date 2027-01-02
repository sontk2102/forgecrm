// Package http is the REST transport for contacts/companies.
package http

import (
	"time"

	"forgecrm/internal/modules/contacts/application"
	"forgecrm/internal/modules/contacts/domain"
)

type contactRequest struct {
	CompanyID    string         `json:"company_id"`
	OwnerID      string         `json:"owner_id"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	Email        string         `json:"email"`
	Phone        string         `json:"phone"`
	Title        string         `json:"title"`
	Source       string         `json:"source"`
	Tags         []string       `json:"tags"`
	CustomFields map[string]any `json:"custom_fields"`
}

func (r contactRequest) toDomain(id string) domain.Contact {
	return domain.Contact{
		ID: id, CompanyID: r.CompanyID, OwnerID: r.OwnerID,
		FirstName: r.FirstName, LastName: r.LastName, Email: r.Email,
		Phone: r.Phone, Title: r.Title, Source: r.Source,
		Tags: r.Tags, CustomFields: r.CustomFields,
	}
}

type contactResponse struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	CompanyID    string         `json:"company_id"`
	CompanyName  string         `json:"company_name"`
	OwnerID      string         `json:"owner_id"`
	OwnerName    string         `json:"owner_name"`
	FirstName    string         `json:"first_name"`
	LastName     string         `json:"last_name"`
	Email        string         `json:"email"`
	Phone        string         `json:"phone"`
	Title        string         `json:"title"`
	Source       string         `json:"source"`
	Tags         []string       `json:"tags"`
	CustomFields map[string]any `json:"custom_fields"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

func toContactResponse(v application.ContactView) contactResponse {
	return contactResponse{
		ID: v.ID, TenantID: v.TenantID, CompanyID: v.CompanyID,
		CompanyName: v.CompanyName, OwnerID: v.OwnerID, OwnerName: v.OwnerName,
		FirstName: v.FirstName, LastName: v.LastName, Email: v.Email,
		Phone: v.Phone, Title: v.Title, Source: v.Source, Tags: v.Tags,
		CustomFields: v.CustomFields, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}

type companyRequest struct {
	OwnerID  string `json:"owner_id"`
	Name     string `json:"name"`
	Industry string `json:"industry"`
	Website  string `json:"website"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Address  string `json:"address"`
	City     string `json:"city"`
}

func (r companyRequest) toDomain(id string) domain.Company {
	return domain.Company{
		ID: id, OwnerID: r.OwnerID, Name: r.Name, Industry: r.Industry,
		Website: r.Website, Phone: r.Phone, Email: r.Email,
		Address: r.Address, City: r.City,
	}
}

type companyResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Industry     string    `json:"industry"`
	Website      string    `json:"website"`
	Phone        string    `json:"phone"`
	Email        string    `json:"email"`
	Address      string    `json:"address"`
	City         string    `json:"city"`
	OwnerID      string    `json:"owner_id"`
	OwnerName    string    `json:"owner_name"`
	ContactCount int       `json:"contact_count"`
	DealCount    int       `json:"deal_count"`
	CreatedAt    time.Time `json:"created_at"`
}

func toCompanyResponse(v application.CompanyView) companyResponse {
	return companyResponse{
		ID: v.ID, Name: v.Name, Industry: v.Industry, Website: v.Website,
		Phone: v.Phone, Email: v.Email, Address: v.Address, City: v.City,
		OwnerID: v.OwnerID, OwnerName: v.OwnerName,
		ContactCount: v.ContactCount, DealCount: v.DealCount, CreatedAt: v.CreatedAt,
	}
}
