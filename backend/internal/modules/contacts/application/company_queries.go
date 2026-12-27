package application

import (
	"context"

	"forgecrm/internal/shared/kernel"
)

func (s *Service) ListCompanies(ctx context.Context, actor kernel.Actor, search string, page kernel.Page) (kernel.PageResult[CompanyView], error) {
	ownerScope := ""
	if actor.Role == kernel.RoleSales {
		ownerScope = actor.UserID
	}
	return s.companies.ListViews(ctx, actor.TenantID, ownerScope, search, page)
}

func (s *Service) GetCompany(ctx context.Context, actor kernel.Actor, id string) (CompanyDetail, error) {
	view, err := s.getCompanyScoped(ctx, actor, id)
	if err != nil {
		return CompanyDetail{}, err
	}
	contacts, err := s.companies.ListContacts(ctx, actor.TenantID, id)
	if err != nil {
		return CompanyDetail{}, err
	}
	deals, err := s.companies.ListDeals(ctx, actor.TenantID, id)
	if err != nil {
		return CompanyDetail{}, err
	}
	return CompanyDetail{CompanyView: view, Contacts: contacts, Deals: deals}, nil
}
