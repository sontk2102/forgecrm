// Package application contains contact/company use cases (CQRS-lite:
// commands mutate through repositories, queries return read views).
package application

import "forgecrm/internal/modules/contacts/domain"

// ContactView is the read model: entity plus joined display names.
type ContactView struct {
	domain.Contact
	CompanyName string
	OwnerName   string
}

type CompanyView struct {
	domain.Company
	OwnerName    string
	ContactCount int
	DealCount    int
}

type CompanyDetail struct {
	CompanyView
	Contacts []ContactView
	Deals    []DealSummary
}

// DealSummary is a cross-module read projection; the sales module owns deals,
// contacts only displays them on the company page.
type DealSummary struct {
	ID        string
	Title     string
	Stage     string
	Value     int64
	OwnerName string
}
