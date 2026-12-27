package application

import (
	"context"

	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/kernel"
)

type SaveCompanyCommand struct {
	Actor   kernel.Actor
	Company domain.Company
}

func (s *Service) CreateCompany(ctx context.Context, cmd SaveCompanyCommand) (CompanyView, error) {
	if cmd.Actor.Role == kernel.RoleSupport {
		return CompanyView{}, apperr.Forbidden("support chỉ được xem công ty")
	}
	company := cmd.Company
	company.ID = kernel.NewID("co")
	company.TenantID = cmd.Actor.TenantID
	if cmd.Actor.Role == kernel.RoleSales || company.OwnerID == "" {
		company.OwnerID = cmd.Actor.UserID
	}
	company.Normalize()
	if err := company.Validate(); err != nil {
		return CompanyView{}, err
	}
	err := s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.companies.Create(ctx, company); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: company.TenantID, ActorID: cmd.Actor.UserID,
			Action: "company.created", EntityType: "company", EntityID: company.ID,
			Detail: company.Name,
		})
	})
	if err != nil {
		return CompanyView{}, err
	}
	return s.companies.GetView(ctx, company.TenantID, company.ID)
}

func (s *Service) UpdateCompany(ctx context.Context, cmd SaveCompanyCommand) (CompanyView, error) {
	existing, err := s.getCompanyScoped(ctx, cmd.Actor, cmd.Company.ID)
	if err != nil {
		return CompanyView{}, err
	}
	if cmd.Actor.Role == kernel.RoleSupport {
		return CompanyView{}, apperr.Forbidden("support chỉ được xem công ty")
	}
	company := cmd.Company
	company.TenantID = cmd.Actor.TenantID
	company.CreatedAt = existing.CreatedAt
	if cmd.Actor.Role == kernel.RoleSales || company.OwnerID == "" {
		company.OwnerID = existing.OwnerID
	}
	company.Normalize()
	if err := company.Validate(); err != nil {
		return CompanyView{}, err
	}
	if err := s.companies.Update(ctx, company); err != nil {
		return CompanyView{}, err
	}
	return s.companies.GetView(ctx, company.TenantID, company.ID)
}

func (s *Service) DeleteCompany(ctx context.Context, actor kernel.Actor, id string) error {
	if _, err := s.getCompanyScoped(ctx, actor, id); err != nil {
		return err
	}
	if actor.Role == kernel.RoleSupport {
		return apperr.Forbidden("support chỉ được xem công ty")
	}
	return s.companies.Delete(ctx, actor.TenantID, id)
}

func (s *Service) getCompanyScoped(ctx context.Context, actor kernel.Actor, id string) (CompanyView, error) {
	view, err := s.companies.GetView(ctx, actor.TenantID, id)
	if err != nil {
		return CompanyView{}, err
	}
	if actor.Role == kernel.RoleSales && view.OwnerID != actor.UserID {
		return CompanyView{}, apperr.NotFound("công ty không tồn tại")
	}
	return view, nil
}
