// Package application contains ticket use cases.
package application

import (
	"context"

	"forgecrm/internal/modules/support/domain"
	"forgecrm/internal/shared/kernel"
)

type TicketView struct {
	domain.Ticket
	ContactName  string
	AssigneeName string
	Overdue      bool
}

type Filter struct {
	TenantID      string
	AssigneeScope string // support: own + unassigned
	Search        string
	Status        string
	Priority      string
	AssigneeID    string
}

type Repository interface {
	Create(ctx context.Context, ticket domain.Ticket) error
	Update(ctx context.Context, ticket domain.Ticket) error
	Get(ctx context.Context, tenantID, id string) (domain.Ticket, error)
	GetView(ctx context.Context, tenantID, id string) (TicketView, error)
	ListViews(ctx context.Context, filter Filter, page kernel.Page) (kernel.PageResult[TicketView], error)
}

type UnitOfWork interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}
