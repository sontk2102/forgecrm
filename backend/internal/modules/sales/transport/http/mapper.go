// Package http is the REST transport for leads/deals.
package http

import (
	"time"

	"forgecrm/internal/modules/sales/application"
	"forgecrm/internal/modules/sales/domain"
)

type leadRequest struct {
	FirstName          string `json:"first_name"`
	LastName           string `json:"last_name"`
	Email              string `json:"email"`
	Phone              string `json:"phone"`
	CompanyName        string `json:"company_name"`
	Source             string `json:"source"`
	Score              int    `json:"score"`
	Territory          string `json:"territory"`
	AssignedTo         string `json:"assigned_to"`
	AssignmentStrategy string `json:"assignment_strategy"`
}

func (r leadRequest) toDomain(id string) domain.Lead {
	return domain.Lead{
		ID: id, FirstName: r.FirstName, LastName: r.LastName, Email: r.Email,
		Phone: r.Phone, CompanyName: r.CompanyName, Source: r.Source,
		Score: r.Score, Territory: r.Territory, AssignedTo: r.AssignedTo,
	}
}

type leadResponse struct {
	ID                 string    `json:"id"`
	FirstName          string    `json:"first_name"`
	LastName           string    `json:"last_name"`
	Email              string    `json:"email"`
	Phone              string    `json:"phone"`
	CompanyName        string    `json:"company_name"`
	Source             string    `json:"source"`
	Status             string    `json:"status"`
	Score              int       `json:"score"`
	Territory          string    `json:"territory"`
	AssignedTo         string    `json:"assigned_to"`
	AssignedName       string    `json:"assigned_name"`
	ConvertedContactID string    `json:"converted_contact_id"`
	ConvertedDealID    string    `json:"converted_deal_id"`
	CreatedAt          time.Time `json:"created_at"`
}

func toLeadResponse(v application.LeadView) leadResponse {
	return leadResponse{
		ID: v.ID, FirstName: v.FirstName, LastName: v.LastName, Email: v.Email,
		Phone: v.Phone, CompanyName: v.CompanyName, Source: v.Source,
		Status: string(v.Status), Score: v.Score, Territory: v.Territory,
		AssignedTo: v.AssignedTo, AssignedName: v.AssignedName,
		ConvertedContactID: v.ConvertedContactID,
		ConvertedDealID:    v.ConvertedDealID, CreatedAt: v.CreatedAt,
	}
}

type dealRequest struct {
	Title             string `json:"title"`
	CompanyID         string `json:"company_id"`
	ContactID         string `json:"contact_id"`
	OwnerID           string `json:"owner_id"`
	Stage             string `json:"stage"`
	Value             int64  `json:"value"`
	Probability       int    `json:"probability"`
	ExpectedCloseDate string `json:"expected_close_date"`
}

func (r dealRequest) toDomain(id string) (domain.Deal, error) {
	deal := domain.Deal{
		ID: id, Title: r.Title, CompanyID: r.CompanyID, ContactID: r.ContactID,
		OwnerID: r.OwnerID, Stage: domain.DealStage(r.Stage), Value: r.Value,
		Probability: r.Probability,
	}
	if r.ExpectedCloseDate != "" {
		parsed, err := time.Parse("2006-01-02", r.ExpectedCloseDate)
		if err != nil {
			return deal, err
		}
		deal.ExpectedCloseDate = &parsed
	}
	return deal, nil
}

type dealResponse struct {
	ID                string    `json:"id"`
	Title             string    `json:"title"`
	CompanyID         string    `json:"company_id"`
	CompanyName       string    `json:"company_name"`
	ContactID         string    `json:"contact_id"`
	ContactName       string    `json:"contact_name"`
	OwnerID           string    `json:"owner_id"`
	OwnerName         string    `json:"owner_name"`
	Stage             string    `json:"stage"`
	Value             int64     `json:"value"`
	Probability       int       `json:"probability"`
	ExpectedCloseDate *string   `json:"expected_close_date"`
	LostReason        string    `json:"lost_reason"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func toDealResponse(v application.DealView) dealResponse {
	resp := dealResponse{
		ID: v.ID, Title: v.Title, CompanyID: v.CompanyID, CompanyName: v.CompanyName,
		ContactID: v.ContactID, ContactName: v.ContactName, OwnerID: v.OwnerID,
		OwnerName: v.OwnerName, Stage: string(v.Stage), Value: v.Value,
		Probability: v.Probability, LostReason: v.LostReason,
		CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
	if v.ExpectedCloseDate != nil {
		formatted := v.ExpectedCloseDate.Format("2006-01-02")
		resp.ExpectedCloseDate = &formatted
	}
	return resp
}
