package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/shared/event"
)

// ClaimedEvent is an outbox row locked by one worker.
type ClaimedEvent struct {
	Event    event.Event
	Attempts int
}

const maxAttempts = 5

// ClaimBatch atomically moves up to limit due events to 'processing' using
// FOR UPDATE SKIP LOCKED, so many workers can poll without double-claiming.
func ClaimBatch(ctx context.Context, pool *pgxpool.Pool, limit int) ([]ClaimedEvent, error) {
	rows, err := pool.Query(ctx, `
		UPDATE outbox_events SET status='processing'
		WHERE id IN (
			SELECT id FROM outbox_events
			WHERE status='pending' AND next_attempt_at <= now()
			ORDER BY created_at
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		)
		RETURNING id, tenant_id, event_type, aggregate_type, aggregate_id, payload, attempts, created_at`, limit)
	if err != nil {
		return nil, fmt.Errorf("claim outbox batch: %w", err)
	}
	defer rows.Close()
	var claimed []ClaimedEvent
	for rows.Next() {
		var c ClaimedEvent
		var payload []byte
		if err := rows.Scan(&c.Event.ID, &c.Event.TenantID, &c.Event.Type,
			&c.Event.AggregateType, &c.Event.AggregateID, &payload,
			&c.Attempts, &c.Event.OccurredAt); err != nil {
			return nil, fmt.Errorf("scan claimed event: %w", err)
		}
		if err := json.Unmarshal(payload, &c.Event.Payload); err != nil {
			c.Event.Payload = map[string]any{}
		}
		claimed = append(claimed, c)
	}
	return claimed, rows.Err()
}

func MarkProcessed(ctx context.Context, pool *pgxpool.Pool, id string) error {
	_, err := pool.Exec(ctx,
		"UPDATE outbox_events SET status='processed', processed_at=now() WHERE id=$1", id)
	return err
}

// MarkFailed applies exponential backoff and dead-letters after maxAttempts.
func MarkFailed(ctx context.Context, pool *pgxpool.Pool, id string, attempts int, cause error) error {
	nextAttempts := attempts + 1
	if nextAttempts >= maxAttempts {
		_, err := pool.Exec(ctx,
			"UPDATE outbox_events SET status='dead', attempts=$2, last_error=$3 WHERE id=$1",
			id, nextAttempts, cause.Error())
		return err
	}
	backoff := time.Duration(1<<nextAttempts) * time.Second
	_, err := pool.Exec(ctx, `
		UPDATE outbox_events
		SET status='pending', attempts=$2, last_error=$3, next_attempt_at=now()+$4::interval
		WHERE id=$1`, id, nextAttempts, cause.Error(), fmt.Sprintf("%d seconds", int(backoff.Seconds())))
	return err
}

// MarkInbox records consumer processing; returns false when this consumer
// already handled the event (duplicate delivery).
func MarkInbox(ctx context.Context, pool *pgxpool.Pool, consumer, eventID string) (bool, error) {
	tag, err := pool.Exec(ctx,
		"INSERT INTO inbox_events (consumer, event_id) VALUES ($1,$2) ON CONFLICT DO NOTHING",
		consumer, eventID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
