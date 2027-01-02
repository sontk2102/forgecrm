// Package event defines domain events and the ports used to publish them
// through the transactional outbox.
package event

import (
	"context"
	"time"
)

// Event is a domain event recorded in the same database transaction as the
// state change that produced it (Transactional Outbox pattern).
type Event struct {
	ID            string
	TenantID      string
	Type          string
	AggregateType string
	AggregateID   string
	Payload       map[string]any
	OccurredAt    time.Time
}

// Well-known event types consumed by the automation engine.
const (
	LeadCreated      = "lead_created"
	ContactCreated   = "contact_created"
	DealStageChanged = "deal_stage_changed"
	TicketCreated    = "ticket_created"
	ImportCompleted  = "import_completed"
)

// Writer is the outbox port. The PostgreSQL adapter writes through the
// transaction carried by ctx, so event and state commit atomically.
type Writer interface {
	Append(ctx context.Context, evt Event) error
}

// Publisher is the seam where Kafka would replace the polling worker
// without touching application code.
type Publisher interface {
	Publish(ctx context.Context, evt Event) error
}
