// Package outbox is the PostgreSQL adapter for the transactional outbox and
// audit ports. Both write through the caller's transaction.
package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

type Writer struct{ pool *pgxpool.Pool }

func NewWriter(pool *pgxpool.Pool) *Writer { return &Writer{pool: pool} }

func (w *Writer) Append(ctx context.Context, evt event.Event) error {
	payload, err := json.Marshal(evt.Payload)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}
	q := database.QuerierFromContext(ctx, w.pool)
	_, err = q.Exec(ctx, `
		INSERT INTO outbox_events (id, tenant_id, event_type, aggregate_type, aggregate_id, payload, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		evt.ID, evt.TenantID, evt.Type, evt.AggregateType, evt.AggregateID, payload, evt.OccurredAt)
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	return nil
}

// AuditWriter implements audit.Writer.
type AuditWriter struct{ pool *pgxpool.Pool }

func NewAuditWriter(pool *pgxpool.Pool) *AuditWriter { return &AuditWriter{pool: pool} }

func (w *AuditWriter) Record(ctx context.Context, entry audit.Entry) error {
	q := database.QuerierFromContext(ctx, w.pool)
	var actorID any
	if entry.ActorID != "" {
		actorID = entry.ActorID
	}
	_, err := q.Exec(ctx, `
		INSERT INTO audit_logs (id, tenant_id, actor_id, action, entity_type, entity_id, detail)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		kernel.NewID("aud"), entry.TenantID, actorID, entry.Action,
		entry.EntityType, entry.EntityID, entry.Detail)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}
