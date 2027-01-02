// Package application contains automation rule management and the engine
// that executes rules when domain events arrive from the outbox.
package application

import (
	"context"

	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/shared/kernel"
)

type RuleRepository interface {
	Create(ctx context.Context, rule domain.Rule) error
	Update(ctx context.Context, rule domain.Rule) error
	Get(ctx context.Context, tenantID, id string) (domain.Rule, error)
	List(ctx context.Context, tenantID string) ([]domain.Rule, error)
	ListEnabledByTrigger(ctx context.Context, tenantID, trigger string) ([]domain.Rule, error)
	SetEnabled(ctx context.Context, tenantID, id string, enabled bool) error
}

type ExecutionRepository interface {
	// Record inserts an execution; inserted=false means this rule already ran
	// for this event (idempotency guard).
	Record(ctx context.Context, execution domain.Execution) (inserted bool, err error)
	UpdateResult(ctx context.Context, executionID, status, detail string) error
	List(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.Execution], error)
}

// ActionEffects is the port through which automation actions touch the rest
// of the system. The postgres adapter implements it; a future microservice
// split would swap it for API clients.
type ActionEffects interface {
	CreateTask(ctx context.Context, tenantID, ownerID, subject, relatedType, relatedID string) error
	SendEmail(ctx context.Context, tenantID, to, subject, body string) error
	AddTagToContact(ctx context.Context, tenantID, contactID, tag string) error
	AssignOwner(ctx context.Context, tenantID, aggregateType, aggregateID, ownerEmail string) (string, error)
}

// EmailSender is the notification channel port (Adapter pattern): the MVP
// ships a simulated adapter, SMTP/SES can replace it later.
type EmailSender interface {
	Send(ctx context.Context, tenantID, to, subject, body string) error
}

// SearchIndexer is the seam for OpenSearch; the MVP adapter is a no-op
// because global search reads PostgreSQL directly.
type SearchIndexer interface {
	Index(ctx context.Context, tenantID, aggregateType, aggregateID string, payload map[string]any) error
}

// WebhookDispatcher is the seam for outbound webhooks.
type WebhookDispatcher interface {
	Dispatch(ctx context.Context, tenantID, eventType string, payload map[string]any) error
}
