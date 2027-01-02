// Package domain holds read models for dashboard/search/admin queries.
// Insights is a read-side module (CQRS query side): it never mutates
// business state.
package domain

import "time"

type KPIs struct {
	Contacts       int   `json:"contacts"`
	Leads          int   `json:"leads"`
	OpenDeals      int   `json:"open_deals"`
	PipelineValue  int64 `json:"pipeline_value"`
	WonValue       int64 `json:"won_value"`
	OpenTickets    int   `json:"open_tickets"`
	OverdueTickets int   `json:"overdue_tickets"`
	TasksDueToday  int   `json:"tasks_due_today"`
}

type FunnelStage struct {
	Stage string `json:"stage"`
	Count int    `json:"count"`
	Value int64  `json:"value"`
}

type ActivityItem struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Subject     string     `json:"subject"`
	RelatedType string     `json:"related_type"`
	RelatedID   string     `json:"related_id"`
	OwnerName   string     `json:"owner_name"`
	DueAt       *time.Time `json:"due_at"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

type TicketItem struct {
	ID           string     `json:"id"`
	Subject      string     `json:"subject"`
	Priority     string     `json:"priority"`
	Status       string     `json:"status"`
	AssigneeName string     `json:"assignee_name"`
	SLADueAt     *time.Time `json:"sla_due_at"`
	Overdue      bool       `json:"overdue"`
}

type Dashboard struct {
	KPIs             KPIs           `json:"kpis"`
	Funnel           []FunnelStage  `json:"funnel"`
	DueTasks         []ActivityItem `json:"due_tasks"`
	SLATickets       []TicketItem   `json:"sla_tickets"`
	RecentActivities []ActivityItem `json:"recent_activities"`
}

type SearchHit struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Sublabel string `json:"sublabel"`
}

type SearchResults struct {
	Contacts  []SearchHit `json:"contacts"`
	Companies []SearchHit `json:"companies"`
	Leads     []SearchHit `json:"leads"`
	Deals     []SearchHit `json:"deals"`
	Tickets   []SearchHit `json:"tickets"`
}

type AuditEntry struct {
	ID         string    `json:"id"`
	ActorName  string    `json:"actor_name"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	Detail     string    `json:"detail"`
	CreatedAt  time.Time `json:"created_at"`
}

type OutboxEntry struct {
	ID            string     `json:"id"`
	EventType     string     `json:"event_type"`
	AggregateType string     `json:"aggregate_type"`
	AggregateID   string     `json:"aggregate_id"`
	Status        string     `json:"status"`
	Attempts      int        `json:"attempts"`
	CreatedAt     time.Time  `json:"created_at"`
	ProcessedAt   *time.Time `json:"processed_at"`
}
