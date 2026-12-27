package application

import (
	"context"

	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type ListLeadsQuery struct {
	Actor      kernel.Actor
	Search     string
	Status     string
	Source     string
	AssignedTo string
	Page       kernel.Page
}

func (s *Service) ListLeads(ctx context.Context, query ListLeadsQuery) (kernel.PageResult[LeadView], error) {
	if query.Actor.Role == kernel.RoleSupport {
		return kernel.PageResult[LeadView]{}, apperr.Forbidden("support không truy cập lead")
	}
	filter := LeadFilter{
		TenantID: query.Actor.TenantID, Search: query.Search,
		Status: query.Status, Source: query.Source, AssignedTo: query.AssignedTo,
	}
	if query.Actor.Role == kernel.RoleSales {
		filter.OwnerScope = query.Actor.UserID
	}
	return s.leads.ListViews(ctx, filter, query.Page)
}

func (s *Service) GetLead(ctx context.Context, actor kernel.Actor, id string) (LeadView, error) {
	if _, err := s.getLeadScoped(ctx, actor, id); err != nil {
		return LeadView{}, err
	}
	return s.leads.GetView(ctx, actor.TenantID, id)
}
