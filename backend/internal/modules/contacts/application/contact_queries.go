package application

import (
	"context"

	"forgecrm/internal/shared/kernel"
)

type ListContactsQuery struct {
	Actor     kernel.Actor
	Search    string
	CompanyID string
	OwnerID   string
	Tag       string
	Page      kernel.Page
}

func (s *Service) ListContacts(ctx context.Context, query ListContactsQuery) (kernel.PageResult[ContactView], error) {
	spec := NewSegmentBuilder(query.Actor).
		Search(query.Search).Company(query.CompanyID).
		Owner(query.OwnerID).Tag(query.Tag).Build()
	return s.contacts.ListViews(ctx, spec, query.Page)
}

func (s *Service) GetContact(ctx context.Context, actor kernel.Actor, id string) (ContactView, error) {
	return s.getContactScoped(ctx, actor, id)
}
