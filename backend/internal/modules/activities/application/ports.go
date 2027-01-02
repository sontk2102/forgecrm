// Package application contains activity use cases.
package application

import (
	"context"

	"forgecrm/internal/modules/activities/domain"
	"forgecrm/internal/shared/kernel"
)

type ActivityView struct {
	domain.Activity
	OwnerName    string
	RelatedLabel string
}

type Filter struct {
	TenantID    string
	OwnerScope  string
	RelatedType string
	RelatedID   string
	Type        string
	Status      string
}

type Repository interface {
	Create(ctx context.Context, activity domain.Activity) error
	Get(ctx context.Context, tenantID, id string) (domain.Activity, error)
	Complete(ctx context.Context, tenantID, id string) error
	Delete(ctx context.Context, tenantID, id string) error
	ListViews(ctx context.Context, filter Filter, page kernel.Page) (kernel.PageResult[ActivityView], error)
}
