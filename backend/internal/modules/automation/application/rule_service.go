package application

import (
	"context"

	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type Service struct {
	rules      RuleRepository
	executions ExecutionRepository
}

func NewService(rules RuleRepository, executions ExecutionRepository) *Service {
	return &Service{rules: rules, executions: executions}
}

func requireManager(actor kernel.Actor) error {
	if !actor.SeesWholeTenant() {
		return apperr.Forbidden("chỉ admin/manager quản lý automation")
	}
	return nil
}

func (s *Service) ListRules(ctx context.Context, actor kernel.Actor) ([]domain.Rule, error) {
	if err := requireManager(actor); err != nil {
		return nil, err
	}
	return s.rules.List(ctx, actor.TenantID)
}

func (s *Service) CreateRule(ctx context.Context, actor kernel.Actor, input domain.Rule) (domain.Rule, error) {
	if err := requireManager(actor); err != nil {
		return domain.Rule{}, err
	}
	rule, err := domain.NewRuleBuilder(actor.TenantID, input.Name).
		WithID(kernel.NewID("rule")).
		On(input.Trigger).
		When(input.ConditionField, input.ConditionOperator, input.ConditionValue).
		Then(input.ActionType, input.ActionConfig).
		Enabled(input.Enabled).
		Build()
	if err != nil {
		return domain.Rule{}, err
	}
	if err := s.rules.Create(ctx, rule); err != nil {
		return domain.Rule{}, err
	}
	return s.rules.Get(ctx, actor.TenantID, rule.ID)
}

func (s *Service) UpdateRule(ctx context.Context, actor kernel.Actor, input domain.Rule) (domain.Rule, error) {
	if err := requireManager(actor); err != nil {
		return domain.Rule{}, err
	}
	existing, err := s.rules.Get(ctx, actor.TenantID, input.ID)
	if err != nil {
		return domain.Rule{}, err
	}
	rule, err := domain.NewRuleBuilder(actor.TenantID, input.Name).
		WithID(existing.ID).
		On(input.Trigger).
		When(input.ConditionField, input.ConditionOperator, input.ConditionValue).
		Then(input.ActionType, input.ActionConfig).
		Enabled(input.Enabled).
		Build()
	if err != nil {
		return domain.Rule{}, err
	}
	rule.CreatedAt = existing.CreatedAt
	if err := s.rules.Update(ctx, rule); err != nil {
		return domain.Rule{}, err
	}
	return s.rules.Get(ctx, actor.TenantID, rule.ID)
}

func (s *Service) ToggleRule(ctx context.Context, actor kernel.Actor, id string, enabled bool) (domain.Rule, error) {
	if err := requireManager(actor); err != nil {
		return domain.Rule{}, err
	}
	if err := s.rules.SetEnabled(ctx, actor.TenantID, id, enabled); err != nil {
		return domain.Rule{}, err
	}
	return s.rules.Get(ctx, actor.TenantID, id)
}

func (s *Service) ListExecutions(ctx context.Context, actor kernel.Actor, page kernel.Page) (kernel.PageResult[domain.Execution], error) {
	if err := requireManager(actor); err != nil {
		return kernel.PageResult[domain.Execution]{}, err
	}
	return s.executions.List(ctx, actor.TenantID, page)
}
