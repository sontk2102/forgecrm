// Package application contains dashboard/search/admin query handlers.
package application

import (
	"context"
	"strings"

	"forgecrm/internal/modules/insights/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

// Repository is the read-side port.
type Repository interface {
	Dashboard(ctx context.Context, actor kernel.Actor) (domain.Dashboard, error)
	Search(ctx context.Context, actor kernel.Actor, query string) (domain.SearchResults, error)
	AuditLogs(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.AuditEntry], error)
	Outbox(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.OutboxEntry], error)
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Dashboard(ctx context.Context, actor kernel.Actor) (domain.Dashboard, error) {
	return s.repo.Dashboard(ctx, actor)
}

func (s *Service) Search(ctx context.Context, actor kernel.Actor, query string) (domain.SearchResults, error) {
	query = strings.TrimSpace(query)
	if len(query) < 2 {
		return domain.SearchResults{
			Contacts: []domain.SearchHit{}, Companies: []domain.SearchHit{},
			Leads: []domain.SearchHit{}, Deals: []domain.SearchHit{},
			Tickets: []domain.SearchHit{},
		}, nil
	}
	return s.repo.Search(ctx, actor, query)
}

func (s *Service) AuditLogs(ctx context.Context, actor kernel.Actor, page kernel.Page) (kernel.PageResult[domain.AuditEntry], error) {
	if !actor.SeesWholeTenant() {
		return kernel.PageResult[domain.AuditEntry]{}, apperr.Forbidden("chỉ admin/manager xem audit log")
	}
	return s.repo.AuditLogs(ctx, actor.TenantID, page)
}

func (s *Service) Outbox(ctx context.Context, actor kernel.Actor, page kernel.Page) (kernel.PageResult[domain.OutboxEntry], error) {
	if !actor.SeesWholeTenant() {
		return kernel.PageResult[domain.OutboxEntry]{}, apperr.Forbidden("chỉ admin/manager xem outbox")
	}
	return s.repo.Outbox(ctx, actor.TenantID, page)
}
