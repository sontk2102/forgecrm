package bootstrap

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/automation/infrastructure/adapters"
	"forgecrm/internal/platform/outbox"
)

// Worker polls the transactional outbox and import queue. Delivery is
// at-least-once; consumers dedupe via inbox + execution uniqueness.
type Worker struct {
	pool    *pgxpool.Pool
	modules *Modules
	log     *slog.Logger
	poll    time.Duration
	indexer *adapters.PostgresSearchIndexer
	webhook *adapters.LoggingWebhookDispatcher
}

func NewWorker(pool *pgxpool.Pool, modules *Modules, log *slog.Logger, poll time.Duration) *Worker {
	return &Worker{
		pool: pool, modules: modules, log: log, poll: poll,
		indexer: adapters.NewPostgresSearchIndexer(log),
		webhook: adapters.NewLoggingWebhookDispatcher(log),
	}
}

// Run loops until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	w.log.Info("worker started", "poll", w.poll.String())
	ticker := time.NewTicker(w.poll)
	defer ticker.Stop()
	for {
		w.tick(ctx)
		select {
		case <-ctx.Done():
			w.log.Info("worker stopped")
			return nil
		case <-ticker.C:
		}
	}
}

func (w *Worker) tick(ctx context.Context) {
	if err := w.processOutbox(ctx); err != nil {
		w.log.ErrorContext(ctx, "outbox processing failed", "error", err.Error())
	}
	for {
		processed, err := w.modules.Imports.Processor.ProcessNext(ctx)
		if err != nil {
			w.log.ErrorContext(ctx, "import processing failed", "error", err.Error())
			break
		}
		if !processed {
			break
		}
	}
}

func (w *Worker) processOutbox(ctx context.Context) error {
	claimed, err := outbox.ClaimBatch(ctx, w.pool, 20)
	if err != nil {
		return err
	}
	for _, item := range claimed {
		evt := item.Event
		if err := w.dispatch(ctx, item); err != nil {
			w.log.ErrorContext(ctx, "event dispatch failed",
				"event_id", evt.ID, "event_type", evt.Type, "error", err.Error())
			if markErr := outbox.MarkFailed(ctx, w.pool, evt.ID, item.Attempts, err); markErr != nil {
				return markErr
			}
			continue
		}
		if err := outbox.MarkProcessed(ctx, w.pool, evt.ID); err != nil {
			return err
		}
	}
	return nil
}

func (w *Worker) dispatch(ctx context.Context, item outbox.ClaimedEvent) error {
	evt := item.Event
	// Inbox dedupe for the automation consumer.
	fresh, err := outbox.MarkInbox(ctx, w.pool, "automation-engine", evt.ID)
	if err != nil {
		return err
	}
	if fresh {
		if err := w.modules.Automation.Engine.Handle(ctx, evt); err != nil {
			return err
		}
	}
	if err := w.indexer.Index(ctx, evt.TenantID, evt.AggregateType, evt.AggregateID, evt.Payload); err != nil {
		return err
	}
	return w.webhook.Dispatch(ctx, evt.TenantID, evt.Type, evt.Payload)
}
