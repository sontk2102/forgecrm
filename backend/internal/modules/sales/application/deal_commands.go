package application

import (
	"context"

	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

type SaveDealCommand struct {
	Actor kernel.Actor
	Deal  domain.Deal
}

func (s *Service) CreateDeal(ctx context.Context, cmd SaveDealCommand) (DealView, error) {
	if cmd.Actor.Role == kernel.RoleSupport {
		return DealView{}, apperr.Forbidden("support không tạo deal")
	}
	deal := cmd.Deal
	deal.ID = kernel.NewID("deal")
	deal.TenantID = cmd.Actor.TenantID
	if cmd.Actor.Role == kernel.RoleSales || deal.OwnerID == "" {
		deal.OwnerID = cmd.Actor.UserID
	}
	deal.Normalize()
	if err := deal.Validate(); err != nil {
		return DealView{}, err
	}
	if deal.Stage.IsClosed() {
		return DealView{}, apperr.Validation("deal mới không thể ở trạng thái đã đóng")
	}
	err := s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.deals.Create(ctx, deal); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: deal.TenantID, ActorID: cmd.Actor.UserID,
			Action: "deal.created", EntityType: "deal", EntityID: deal.ID,
			Detail: deal.Title,
		})
	})
	if err != nil {
		return DealView{}, err
	}
	return s.deals.GetView(ctx, deal.TenantID, deal.ID)
}

func (s *Service) UpdateDeal(ctx context.Context, cmd SaveDealCommand) (DealView, error) {
	existing, err := s.getDealScoped(ctx, cmd.Actor, cmd.Deal.ID)
	if err != nil {
		return DealView{}, err
	}
	deal := cmd.Deal
	deal.TenantID = cmd.Actor.TenantID
	deal.Stage = existing.Stage
	deal.ClosedAt = existing.ClosedAt
	deal.LostReason = existing.LostReason
	deal.CreatedAt = existing.CreatedAt
	if cmd.Actor.Role == kernel.RoleSales || deal.OwnerID == "" {
		deal.OwnerID = existing.OwnerID
	}
	deal.Normalize()
	deal.Probability = cmd.Deal.Probability
	if deal.Probability == 0 {
		deal.Probability = existing.Probability
	}
	if err := deal.Validate(); err != nil {
		return DealView{}, err
	}
	if err := s.deals.Update(ctx, deal); err != nil {
		return DealView{}, err
	}
	return s.deals.GetView(ctx, deal.TenantID, deal.ID)
}

// ChangeDealStage runs the state machine and emits deal_stage_changed via
// the outbox in the same transaction.
func (s *Service) ChangeDealStage(ctx context.Context, actor kernel.Actor, id string, stage domain.DealStage, lostReason string) (DealView, error) {
	deal, err := s.getDealScoped(ctx, actor, id)
	if err != nil {
		return DealView{}, err
	}
	from := deal.Stage
	if err := deal.TransitionTo(stage, lostReason, s.clock.Now()); err != nil {
		return DealView{}, err
	}
	err = s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.deals.Update(ctx, deal); err != nil {
			return err
		}
		if from != stage {
			if err := s.events.Append(ctx, event.Event{
				ID: kernel.NewID("evt"), TenantID: deal.TenantID,
				Type: event.DealStageChanged, AggregateType: "deal", AggregateID: deal.ID,
				OccurredAt: s.clock.Now(),
				Payload: map[string]any{
					"deal_id": deal.ID, "title": deal.Title,
					"from_stage": string(from), "stage": string(stage),
					"value": deal.Value, "owner_id": deal.OwnerID,
				},
			}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: deal.TenantID, ActorID: actor.UserID,
			Action: "deal.stage_changed", EntityType: "deal", EntityID: deal.ID,
			Detail: string(from) + " -> " + string(stage),
		})
	})
	if err != nil {
		return DealView{}, err
	}
	return s.deals.GetView(ctx, actor.TenantID, id)
}

func (s *Service) getDealScoped(ctx context.Context, actor kernel.Actor, id string) (domain.Deal, error) {
	deal, err := s.deals.Get(ctx, actor.TenantID, id)
	if err != nil {
		return domain.Deal{}, err
	}
	if actor.Role == kernel.RoleSales && deal.OwnerID != actor.UserID {
		return domain.Deal{}, apperr.NotFound("deal không tồn tại")
	}
	if actor.Role == kernel.RoleSupport {
		return domain.Deal{}, apperr.Forbidden("support không truy cập deal")
	}
	return deal, nil
}
