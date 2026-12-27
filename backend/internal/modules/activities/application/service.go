package application

import (
	"context"

	"forgecrm/internal/modules/activities/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, actor kernel.Actor, activity domain.Activity) (ActivityView, error) {
	activity.ID = kernel.NewID("act")
	activity.TenantID = actor.TenantID
	activity.OwnerID = actor.UserID
	activity.Normalize()
	if err := activity.Validate(); err != nil {
		return ActivityView{}, err
	}
	if err := s.repo.Create(ctx, activity); err != nil {
		return ActivityView{}, err
	}
	return ActivityView{Activity: activity, OwnerName: actor.FullName}, nil
}

type ListQuery struct {
	Actor       kernel.Actor
	RelatedType string
	RelatedID   string
	Type        string
	Status      string
	Mine        bool
	Page        kernel.Page
}

func (s *Service) List(ctx context.Context, query ListQuery) (kernel.PageResult[ActivityView], error) {
	filter := Filter{
		TenantID: query.Actor.TenantID, RelatedType: query.RelatedType,
		RelatedID: query.RelatedID, Type: query.Type, Status: query.Status,
	}
	// Timeline of a record is visible to the tenant team; the personal task
	// list (mine=true or no related record for sales/support) is scoped.
	if query.Mine || (!query.Actor.SeesWholeTenant() && query.RelatedID == "") {
		filter.OwnerScope = query.Actor.UserID
	}
	return s.repo.ListViews(ctx, filter, query.Page)
}

func (s *Service) Complete(ctx context.Context, actor kernel.Actor, id string) error {
	activity, err := s.repo.Get(ctx, actor.TenantID, id)
	if err != nil {
		return err
	}
	if !actor.SeesWholeTenant() && activity.OwnerID != actor.UserID {
		return apperr.NotFound("hoạt động không tồn tại")
	}
	return s.repo.Complete(ctx, actor.TenantID, id)
}

func (s *Service) Delete(ctx context.Context, actor kernel.Actor, id string) error {
	activity, err := s.repo.Get(ctx, actor.TenantID, id)
	if err != nil {
		return err
	}
	if !actor.SeesWholeTenant() && activity.OwnerID != actor.UserID {
		return apperr.NotFound("hoạt động không tồn tại")
	}
	return s.repo.Delete(ctx, actor.TenantID, id)
}
