package application

import (
	"context"

	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type ListDealsQuery struct {
	Actor   kernel.Actor
	Search  string
	Stage   string
	OwnerID string
	Page    kernel.Page
}

func (s *Service) ListDeals(ctx context.Context, query ListDealsQuery) (kernel.PageResult[DealView], error) {
	if query.Actor.Role == kernel.RoleSupport {
		return kernel.PageResult[DealView]{}, apperr.Forbidden("support không truy cập deal")
	}
	filter := DealFilter{
		TenantID: query.Actor.TenantID, Search: query.Search,
		Stage: query.Stage, OwnerID: query.OwnerID,
	}
	if query.Actor.Role == kernel.RoleSales {
		filter.OwnerScope = query.Actor.UserID
	}
	return s.deals.ListViews(ctx, filter, query.Page)
}

func (s *Service) GetDeal(ctx context.Context, actor kernel.Actor, id string) (DealView, error) {
	if _, err := s.getDealScoped(ctx, actor, id); err != nil {
		return DealView{}, err
	}
	return s.deals.GetView(ctx, actor.TenantID, id)
}
