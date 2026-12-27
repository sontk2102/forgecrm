package application

import (
	"forgecrm/internal/shared/audit"
	"forgecrm/internal/shared/event"
	"forgecrm/internal/shared/kernel"
)

// Service bundles lead/deal use cases with their ports.
type Service struct {
	leads      LeadRepository
	deals      DealRepository
	assignment AssignmentRepository
	contacts   ContactDirectory
	uow        UnitOfWork
	events     event.Writer
	audit      audit.Writer
	clock      kernel.Clock
}

func NewService(leads LeadRepository, deals DealRepository,
	assignment AssignmentRepository, contacts ContactDirectory,
	uow UnitOfWork, events event.Writer, auditWriter audit.Writer,
	clock kernel.Clock) *Service {
	return &Service{leads: leads, deals: deals, assignment: assignment,
		contacts: contacts, uow: uow, events: events, audit: auditWriter, clock: clock}
}
