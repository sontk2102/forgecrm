package application

import (
	"context"
	"strings"

	contactdomain "forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/kernel"
)

type ConvertLeadCommand struct {
	Actor     kernel.Actor
	LeadID    string
	DealTitle string
	DealValue int64
}

type ConvertLeadResult struct {
	ContactID string
	CompanyID string
	DealID    string
}

// ConvertLead turns a qualified lead into contact + company + deal in ONE
// transaction (Unit of Work). Re-converting is a conflict, and the lead row
// is locked by the status check inside the transaction.
func (s *Service) ConvertLead(ctx context.Context, cmd ConvertLeadCommand) (ConvertLeadResult, error) {
	var result ConvertLeadResult
	err := s.uow.WithinTx(ctx, func(ctx context.Context) error {
		lead, err := s.getLeadScoped(ctx, cmd.Actor, cmd.LeadID)
		if err != nil {
			return err
		}
		if lead.Status == domain.LeadConverted {
			return apperr.Conflict("lead đã được chuyển đổi trước đó")
		}
		if lead.Status == domain.LeadUnqualified {
			return apperr.Conflict("lead không đạt điều kiện, không chuyển đổi được")
		}

		companyID, err := s.ensureCompany(ctx, cmd.Actor, lead)
		if err != nil {
			return err
		}
		contactID, err := s.ensureContact(ctx, lead, companyID)
		if err != nil {
			return err
		}

		title := strings.TrimSpace(cmd.DealTitle)
		if title == "" {
			title = "Cơ hội từ " + lead.FullName()
		}
		deal := domain.Deal{
			ID: kernel.NewID("deal"), TenantID: lead.TenantID,
			CompanyID: companyID, ContactID: contactID, OwnerID: lead.AssignedTo,
			Title: title, Stage: domain.StageQualified, Value: cmd.DealValue,
		}
		deal.Normalize()
		if err := deal.Validate(); err != nil {
			return err
		}
		if err := s.deals.Create(ctx, deal); err != nil {
			return err
		}
		if err := s.leads.MarkConverted(ctx, lead.TenantID, lead.ID, contactID, deal.ID); err != nil {
			return err
		}
		result = ConvertLeadResult{ContactID: contactID, CompanyID: companyID, DealID: deal.ID}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: lead.TenantID, ActorID: cmd.Actor.UserID,
			Action: "lead.converted", EntityType: "lead", EntityID: lead.ID,
			Detail: lead.FullName(),
		})
	})
	return result, err
}

func (s *Service) ensureCompany(ctx context.Context, actor kernel.Actor, lead domain.Lead) (string, error) {
	if lead.CompanyName == "" {
		return "", nil
	}
	existing, found, err := s.contacts.FindCompanyByName(ctx, lead.TenantID, lead.CompanyName)
	if err != nil {
		return "", err
	}
	if found {
		return existing.ID, nil
	}
	company := contactdomain.Company{
		ID: kernel.NewID("co"), TenantID: lead.TenantID,
		OwnerID: lead.AssignedTo, Name: lead.CompanyName,
	}
	company.Normalize()
	if err := s.contacts.CreateCompany(ctx, company); err != nil {
		return "", err
	}
	_ = actor
	return company.ID, nil
}

func (s *Service) ensureContact(ctx context.Context, lead domain.Lead, companyID string) (string, error) {
	existing, found, err := s.contacts.FindDuplicateContact(ctx, lead.TenantID, lead.Email, lead.Phone)
	if err != nil {
		return "", err
	}
	if found {
		return existing.ID, nil
	}
	contact := contactdomain.Contact{
		ID: kernel.NewID("ct"), TenantID: lead.TenantID, CompanyID: companyID,
		OwnerID: lead.AssignedTo, FirstName: lead.FirstName, LastName: lead.LastName,
		Email: lead.Email, Phone: lead.Phone, Source: lead.Source,
		Tags: []string{"converted-lead"}, CustomFields: map[string]any{},
	}
	contact.Normalize()
	if err := s.contacts.CreateContact(ctx, contact); err != nil {
		return "", err
	}
	return contact.ID, nil
}
