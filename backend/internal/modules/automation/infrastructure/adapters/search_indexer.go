package adapters

import (
	"context"
	"log/slog"
)

// PostgresSearchIndexer is the MVP search adapter: global search queries
// PostgreSQL directly, so indexing is a deliberate no-op that keeps the
// worker pipeline identical to the future OpenSearch version.
type PostgresSearchIndexer struct {
	log *slog.Logger
}

func NewPostgresSearchIndexer(log *slog.Logger) *PostgresSearchIndexer {
	return &PostgresSearchIndexer{log: log}
}

func (i *PostgresSearchIndexer) Index(ctx context.Context, tenantID, aggregateType, aggregateID string, _ map[string]any) error {
	i.log.DebugContext(ctx, "search index (postgres, no-op)",
		"tenant_id", tenantID, "aggregate", aggregateType+"/"+aggregateID)
	return nil
}

// LoggingWebhookDispatcher records webhook intent; real HTTP delivery with
// signing and retries replaces it without touching the worker.
type LoggingWebhookDispatcher struct {
	log *slog.Logger
}

func NewLoggingWebhookDispatcher(log *slog.Logger) *LoggingWebhookDispatcher {
	return &LoggingWebhookDispatcher{log: log}
}

func (d *LoggingWebhookDispatcher) Dispatch(ctx context.Context, tenantID, eventType string, _ map[string]any) error {
	d.log.DebugContext(ctx, "webhook dispatch (simulated)",
		"tenant_id", tenantID, "event_type", eventType)
	return nil
}
