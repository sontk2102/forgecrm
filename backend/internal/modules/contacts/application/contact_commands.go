package application

import (
	"context"
	"fmt"

	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

// Service holds contact/company use cases. Dependencies are ports only.
type Service struct {
	contacts  ContactRepository
	companies CompanyRepository
	uow       UnitOfWork
	events    event.Writer
	audit     audit.Writer
	clock     kernel.Clock
}

func NewService(contacts ContactRepository, companies CompanyRepository,
	uow UnitOfWork, events event.Writer, auditWriter audit.Writer, clock kernel.Clock) *Service {
	return &Service{contacts: contacts, companies: companies, uow: uow,
		events: events, audit: auditWriter, clock: clock}
}

type SaveContactCommand struct {
	Actor   kernel.Actor
	Contact domain.Contact
}

// CreateContact validates, dedupes and records contact + outbox event +
// audit entry in one transaction.
func (s *Service) CreateContact(ctx context.Context, cmd SaveContactCommand) (ContactView, error) {
	if cmd.Actor.Role == kernel.RoleSupport {
		return ContactView{}, apperr.Forbidden("support chỉ được xem liên hệ")
	}
	contact := cmd.Contact
	contact.ID = kernel.NewID("ct")
	contact.TenantID = cmd.Actor.TenantID
	if cmd.Actor.Role == kernel.RoleSales || contact.OwnerID == "" {
		contact.OwnerID = cmd.Actor.UserID
	}
	contact.Normalize()
	if err := contact.Validate(); err != nil {
		return ContactView{}, err
	}
	err := s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if dup, found, err := s.contacts.FindDuplicate(ctx, contact.TenantID, contact.Email, contact.Phone, ""); err != nil {
			return err
		} else if found {
			return apperr.Conflict(fmt.Sprintf("liên hệ đã tồn tại: %s (%s)", dup.FullName(), dup.Email))
		}
		if err := s.contacts.Create(ctx, contact); err != nil {
			return err
		}
		if err := s.events.Append(ctx, s.contactCreatedEvent(contact)); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: contact.TenantID, ActorID: cmd.Actor.UserID,
			Action: "contact.created", EntityType: "contact", EntityID: contact.ID,
			Detail: contact.FullName(),
		})
	})
	if err != nil {
		return ContactView{}, err
	}
	return s.contacts.GetView(ctx, contact.TenantID, contact.ID)
}

func (s *Service) contactCreatedEvent(contact domain.Contact) event.Event {
	return event.Event{
		ID: kernel.NewID("evt"), TenantID: contact.TenantID,
		Type: event.ContactCreated, AggregateType: "contact", AggregateID: contact.ID,
		OccurredAt: s.clock.Now(),
		Payload: map[string]any{
			"contact_id": contact.ID, "email": contact.Email,
			"source": contact.Source, "owner_id": contact.OwnerID,
			"full_name": contact.FullName(),
		},
	}
}

func (s *Service) UpdateContact(ctx context.Context, cmd SaveContactCommand) (ContactView, error) {
	existing, err := s.getContactScoped(ctx, cmd.Actor, cmd.Contact.ID)
	if err != nil {
		return ContactView{}, err
	}
	if cmd.Actor.Role == kernel.RoleSupport {
		return ContactView{}, apperr.Forbidden("support chỉ được xem liên hệ")
	}
	contact := cmd.Contact
	contact.TenantID = cmd.Actor.TenantID
	contact.CreatedAt = existing.CreatedAt
	if cmd.Actor.Role == kernel.RoleSales {
		contact.OwnerID = existing.OwnerID
	} else if contact.OwnerID == "" {
		contact.OwnerID = existing.OwnerID
	}
	contact.Normalize()
	if err := contact.Validate(); err != nil {
		return ContactView{}, err
	}
	err = s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if dup, found, err := s.contacts.FindDuplicate(ctx, contact.TenantID, contact.Email, contact.Phone, contact.ID); err != nil {
			return err
		} else if found {
			return apperr.Conflict(fmt.Sprintf("trùng với liên hệ %s (%s)", dup.FullName(), dup.Email))
		}
		if err := s.contacts.Update(ctx, contact); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: contact.TenantID, ActorID: cmd.Actor.UserID,
			Action: "contact.updated", EntityType: "contact", EntityID: contact.ID,
			Detail: contact.FullName(),
		})
	})
	if err != nil {
		return ContactView{}, err
	}
	return s.contacts.GetView(ctx, contact.TenantID, contact.ID)
}

func (s *Service) DeleteContact(ctx context.Context, actor kernel.Actor, id string) error {
	if _, err := s.getContactScoped(ctx, actor, id); err != nil {
		return err
	}
	if actor.Role == kernel.RoleSupport {
		return apperr.Forbidden("support chỉ được xem liên hệ")
	}
	return s.uow.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.contacts.Delete(ctx, actor.TenantID, id); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			TenantID: actor.TenantID, ActorID: actor.UserID,
			Action: "contact.deleted", EntityType: "contact", EntityID: id,
		})
	})
}

// getContactScoped hides records outside the actor's data scope as 404.
func (s *Service) getContactScoped(ctx context.Context, actor kernel.Actor, id string) (ContactView, error) {
	view, err := s.contacts.GetView(ctx, actor.TenantID, id)
	if err != nil {
		return ContactView{}, err
	}
	if actor.Role == kernel.RoleSales && view.OwnerID != actor.UserID {
		return ContactView{}, apperr.NotFound("liên hệ không tồn tại")
	}
	return view, nil
}
