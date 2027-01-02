// Package domain holds tenant settings and team read models.
package domain

type Settings struct {
	TenantID           string `json:"tenant_id"`
	TenantName         string `json:"tenant_name"`
	AssignmentStrategy string `json:"assignment_strategy"`
}

type TeamMember struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	FullName    string `json:"full_name"`
	Role        string `json:"role"`
	Territory   string `json:"territory"`
	OpenLeads   int    `json:"open_leads"`
	OpenDeals   int    `json:"open_deals"`
	OpenTickets int    `json:"open_tickets"`
}
