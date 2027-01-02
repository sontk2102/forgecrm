package application

import (
	"context"

	"forgecrm/internal/modules/sales/application/intake"
	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

type CreateLeadCommand struct {
	Actor              kernel.Actor
	Lead               domain.Lead
	AssignmentStrategy string
}

// CreateLead runs the intake chain, then persists lead + outbox event +
// audit in one transaction so automation can never miss a lead.
func (s *Service) CreateLead(ctx context.Context, cmd CreateLeadCommand) (LeadView, error) {
	if cmd.Actor.Role == kernel.RoleSupport {
		return LeadView{}, apperr.Forbidden("support không tạo lead")
	}
	lead := cmd.Lead
	lead.ID = kernel.NewID("lead")
	lead.TenantID = cmd.Actor.TenantID
	lead.Status = domain.LeadNew
	if cmd.Actor.Role == kernel.RoleSales {
		lead.AssignedTo = ""
	}

	intakeCtx := &intake.Context{Actor: cmd.Actor, Lead: lead, StrategyName: cmd.AssignmentStrategy}
	pipeline := intake.NewPipeline(
		intake.NormalizeStep{},
		intake.ValidateStep{},
		intake.DedupeStep{Checker: s},
		intake.AssignStep{Source: s.assignment},
		intake.ScoreStep{},
	)
	err := s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if err := pipeline.Run(ctx, intakeCtx); err != nil {
			return err
		}
		lead = intakeCtx.Lead
		if err := s.leads.Create(ctx, lead); err != nil {
			return err
		}
		if err := s.events.Append(ctx, event.Event{
			ID: kernel.NewID("evt"), TenantID: lead.TenantID,
			Type: event.LeadCreated, AggregateType: "lead", AggregateID: lead.ID,
			OccurredAt: s.clock.Now(),
			Payload: map[string]any{
				"lead_id": lead.ID, "email": lead.Email, "source": lead.Source,
				"score": lead.Score, "territory": lead.Territory,
				"assigned_to": lead.AssignedTo, "full_name": lead.FullName(),
				"company_name": lead.CompanyName,
			},
		}); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: lead.TenantID, ActorID: cmd.Actor.UserID,
			Action: "lead.created", EntityType: "lead", EntityID: lead.ID,
			Detail: lead.FullName(),
		})
	})
	if err != nil {
		return LeadView{}, err
	}
	return s.leads.GetView(ctx, lead.TenantID, lead.ID)
}

// FindDuplicateLead / FindDuplicateContact adapt repositories to the intake
// chain's DuplicateChecker port.
func (s *Service) FindDuplicateLead(ctx context.Context, tenantID, email, phone string) (domain.Lead, bool, error) {
	return s.leads.FindDuplicate(ctx, tenantID, email, phone, "")
}

func (s *Service) FindDuplicateContact(ctx context.Context, tenantID, email, phone string) (bool, error) {
	_, found, err := s.contacts.FindDuplicateContact(ctx, tenantID, email, phone)
	return found, err
}

type UpdateLeadCommand struct {
	Actor kernel.Actor
	Lead  domain.Lead
}

func (s *Service) UpdateLead(ctx context.Context, cmd UpdateLeadCommand) (LeadView, error) {
	existing, err := s.getLeadScoped(ctx, cmd.Actor, cmd.Lead.ID)
	if err != nil {
		return LeadView{}, err
	}
	if existing.Status == domain.LeadConverted {
		return LeadView{}, apperr.Conflict("lead đã chuyển đổi, không sửa được")
	}
	lead := cmd.Lead
	lead.TenantID = cmd.Actor.TenantID
	lead.Status = existing.Status
	lead.ConvertedContactID = existing.ConvertedContactID
	lead.ConvertedDealID = existing.ConvertedDealID
	lead.CreatedAt = existing.CreatedAt
	if cmd.Actor.Role == kernel.RoleSales {
		lead.AssignedTo = existing.AssignedTo
	} else if lead.AssignedTo == "" {
		lead.AssignedTo = existing.AssignedTo
	}
	lead.Normalize()
	if err := lead.Validate(); err != nil {
		return LeadView{}, err
	}
	if err := s.leads.Update(ctx, lead); err != nil {
		return LeadView{}, err
	}
	return s.leads.GetView(ctx, lead.TenantID, lead.ID)
}

func (s *Service) ChangeLeadStatus(ctx context.Context, actor kernel.Actor, id string, status domain.LeadStatus) (LeadView, error) {
	lead, err := s.getLeadScoped(ctx, actor, id)
	if err != nil {
		return LeadView{}, err
	}
	if err := lead.TransitionTo(status); err != nil {
		return LeadView{}, err
	}
	if err := s.leads.Update(ctx, lead); err != nil {
		return LeadView{}, err
	}
	return s.leads.GetView(ctx, actor.TenantID, id)
}

func (s *Service) getLeadScoped(ctx context.Context, actor kernel.Actor, id string) (domain.Lead, error) {
	lead, err := s.leads.Get(ctx, actor.TenantID, id)
	if err != nil {
		return domain.Lead{}, err
	}
	if actor.Role == kernel.RoleSales && lead.AssignedTo != actor.UserID {
		return domain.Lead{}, apperr.NotFound("lead không tồn tại")
	}
	if actor.Role == kernel.RoleSupport {
		return domain.Lead{}, apperr.Forbidden("support không truy cập lead")
	}
	return lead, nil
}
