package application

import (
	"context"
	"log/slog"

	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

// Engine consumes domain events from the outbox and runs matching rules.
// Idempotency is enforced by the UNIQUE(rule_id, event_id) execution record:
// a redelivered event inserts nothing and executes nothing twice.
type Engine struct {
	rules      RuleRepository
	executions ExecutionRepository
	effects    ActionEffects
	log        *slog.Logger
}

func NewEngine(rules RuleRepository, executions ExecutionRepository,
	effects ActionEffects, log *slog.Logger) *Engine {
	return &Engine{rules: rules, executions: executions, effects: effects, log: log}
}

// Handle processes one event; returning an error asks the worker to retry
// the whole event later (already-executed rules stay deduplicated).
func (e *Engine) Handle(ctx context.Context, evt event.Event) error {
	rules, err := e.rules.ListEnabledByTrigger(ctx, evt.TenantID, evt.Type)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		if err := e.runRule(ctx, rule, evt); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) runRule(ctx context.Context, rule domain.Rule, evt event.Event) error {
	execution := domain.Execution{
		ID: kernel.NewID("exec"), TenantID: evt.TenantID, RuleID: rule.ID,
		EventID: evt.ID, EventType: evt.Type, Status: "success",
	}
	inserted, err := e.executions.Record(ctx, execution)
	if err != nil {
		return err
	}
	if !inserted {
		e.log.InfoContext(ctx, "automation duplicate event skipped",
			"rule_id", rule.ID, "event_id", evt.ID)
		return nil
	}
	if !rule.Matches(evt.Payload) {
		return e.executions.UpdateResult(ctx, execution.ID, "skipped", "điều kiện không khớp")
	}
	action, err := NewAction(rule)
	if err != nil {
		return e.executions.UpdateResult(ctx, execution.ID, "failed", err.Error())
	}
	detail, err := action.Execute(ctx, evt, e.effects)
	if err != nil {
		_ = e.executions.UpdateResult(ctx, execution.ID, "failed", err.Error())
		return err
	}
	return e.executions.UpdateResult(ctx, execution.ID, "success", detail)
}
