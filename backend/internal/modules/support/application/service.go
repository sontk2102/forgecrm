package application

import (
	"context"

	"forgecrm/internal/modules/support/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

type Service struct {
	repo   Repository
	uow    UnitOfWork
	events event.Writer
	audit  audit.Writer
	clock  kernel.Clock
}

func NewService(repo Repository, uow UnitOfWork, events event.Writer,
	auditWriter audit.Writer, clock kernel.Clock) *Service {
	return &Service{repo: repo, uow: uow, events: events, audit: auditWriter, clock: clock}
}

func (s *Service) Create(ctx context.Context, actor kernel.Actor, ticket domain.Ticket) (TicketView, error) {
	ticket.ID = kernel.NewID("tkt")
	ticket.TenantID = actor.TenantID
	ticket.Status = domain.StatusNew
	if ticket.AssigneeID == "" && actor.Role == kernel.RoleSupport {
		ticket.AssigneeID = actor.UserID
	}
	ticket.Normalize(s.clock.Now())
	if err := ticket.Validate(); err != nil {
		return TicketView{}, err
	}
	err := s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, ticket); err != nil {
			return err
		}
		if err := s.events.Append(ctx, event.Event{
			ID: kernel.NewID("evt"), TenantID: ticket.TenantID,
			Type: event.TicketCreated, AggregateType: "ticket", AggregateID: ticket.ID,
			OccurredAt: s.clock.Now(),
			Payload: map[string]any{
				"ticket_id": ticket.ID, "subject": ticket.Subject,
				"priority": ticket.Priority, "assignee_id": ticket.AssigneeID,
				"contact_id": ticket.ContactID,
			},
		}); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: ticket.TenantID, ActorID: actor.UserID,
			Action: "ticket.created", EntityType: "ticket", EntityID: ticket.ID,
			Detail: ticket.Subject,
		})
	})
	if err != nil {
		return TicketView{}, err
	}
	return s.withOverdue(s.repo.GetView(ctx, ticket.TenantID, ticket.ID))
}

func (s *Service) Update(ctx context.Context, actor kernel.Actor, ticket domain.Ticket) (TicketView, error) {
	existing, err := s.getScoped(ctx, actor, ticket.ID)
	if err != nil {
		return TicketView{}, err
	}
	ticket.TenantID = actor.TenantID
	ticket.Status = existing.Status
	ticket.SLADueAt = existing.SLADueAt
	ticket.ResolvedAt = existing.ResolvedAt
	ticket.CreatedAt = existing.CreatedAt
	if ticket.AssigneeID == "" {
		ticket.AssigneeID = existing.AssigneeID
	}
	ticket.Normalize(s.clock.Now())
	ticket.SLADueAt = existing.SLADueAt
	if err := ticket.Validate(); err != nil {
		return TicketView{}, err
	}
	if err := s.repo.Update(ctx, ticket); err != nil {
		return TicketView{}, err
	}
	return s.withOverdue(s.repo.GetView(ctx, ticket.TenantID, ticket.ID))
}

func (s *Service) ChangeStatus(ctx context.Context, actor kernel.Actor, id string, status domain.Status) (TicketView, error) {
	ticket, err := s.getScoped(ctx, actor, id)
	if err != nil {
		return TicketView{}, err
	}
	if err := ticket.TransitionTo(status, s.clock.Now()); err != nil {
		return TicketView{}, err
	}
	// Claiming an unassigned ticket by moving it forward.
	if ticket.AssigneeID == "" && actor.Role == kernel.RoleSupport {
		ticket.AssigneeID = actor.UserID
	}
	if err := s.repo.Update(ctx, ticket); err != nil {
		return TicketView{}, err
	}
	return s.withOverdue(s.repo.GetView(ctx, actor.TenantID, id))
}

type ListQuery struct {
	Actor      kernel.Actor
	Search     string
	Status     string
	Priority   string
	AssigneeID string
	Page       kernel.Page
}

func (s *Service) List(ctx context.Context, query ListQuery) (kernel.PageResult[TicketView], error) {
	filter := Filter{
		TenantID: query.Actor.TenantID, Search: query.Search,
		Status: query.Status, Priority: query.Priority, AssigneeID: query.AssigneeID,
	}
	if query.Actor.Role == kernel.RoleSupport {
		filter.AssigneeScope = query.Actor.UserID
	}
	result, err := s.repo.ListViews(ctx, filter, query.Page)
	if err != nil {
		return result, err
	}
	for i := range result.Items {
		result.Items[i].Overdue = result.Items[i].Ticket.Overdue(s.clock.Now())
	}
	return result, nil
}

func (s *Service) Get(ctx context.Context, actor kernel.Actor, id string) (TicketView, error) {
	if _, err := s.getScoped(ctx, actor, id); err != nil {
		return TicketView{}, err
	}
	return s.withOverdue(s.repo.GetView(ctx, actor.TenantID, id))
}

func (s *Service) getScoped(ctx context.Context, actor kernel.Actor, id string) (domain.Ticket, error) {
	ticket, err := s.repo.Get(ctx, actor.TenantID, id)
	if err != nil {
		return domain.Ticket{}, err
	}
	if actor.Role == kernel.RoleSupport &&
		ticket.AssigneeID != "" && ticket.AssigneeID != actor.UserID {
		return domain.Ticket{}, apperr.NotFound("ticket không tồn tại")
	}
	return ticket, nil
}

func (s *Service) withOverdue(view TicketView, err error) (TicketView, error) {
	if err != nil {
		return view, err
	}
	view.Overdue = view.Ticket.Overdue(s.clock.Now())
	return view, nil
}
