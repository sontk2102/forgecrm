// Package application contains tenant settings/team use cases.
package application

import (
	"context"

	salesdomain "forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/modules/tenant/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type Repository interface {
	Settings(ctx context.Context, tenantID string) (domain.Settings, error)
	UpdateAssignmentStrategy(ctx context.Context, tenantID, strategy string) error
	Team(ctx context.Context, tenantID string) ([]domain.TeamMember, error)
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Settings(ctx context.Context, actor kernel.Actor) (domain.Settings, error) {
	return s.repo.Settings(ctx, actor.TenantID)
}

func (s *Service) UpdateSettings(ctx context.Context, actor kernel.Actor, strategy string) (domain.Settings, error) {
	if !actor.IsAdmin() {
		return domain.Settings{}, apperr.Forbidden("chỉ admin đổi cấu hình tenant")
	}
	if _, err := salesdomain.StrategyByName(strategy); err != nil {
		return domain.Settings{}, err
	}
	if err := s.repo.UpdateAssignmentStrategy(ctx, actor.TenantID, strategy); err != nil {
		return domain.Settings{}, err
	}
	return s.repo.Settings(ctx, actor.TenantID)
}

func (s *Service) Team(ctx context.Context, actor kernel.Actor) ([]domain.TeamMember, error) {
	if !actor.SeesWholeTenant() {
		return nil, apperr.Forbidden("chỉ admin/manager xem danh sách đội")
	}
	return s.repo.Team(ctx, actor.TenantID)
}
