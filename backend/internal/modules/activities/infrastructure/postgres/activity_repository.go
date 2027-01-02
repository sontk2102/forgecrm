// Package postgres is the PostgreSQL adapter for activities.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/activities/application"
	"forgecrm/internal/modules/activities/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *Repository) Create(ctx context.Context, a domain.Activity) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO activities (id, tenant_id, type, subject, body, related_type,
			related_id, owner_id, due_at, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		a.ID, a.TenantID, a.Type, a.Subject, a.Body, a.RelatedType,
		a.RelatedID, nullable(a.OwnerID), a.DueAt, a.Status)
	if err != nil {
		return apperr.Internal("tạo hoạt động thất bại", err)
	}
	return nil
}

const activityColumns = `a.id, a.tenant_id, a.type, a.subject, a.body, a.related_type,
	a.related_id, COALESCE(a.owner_id,''), a.due_at, a.completed_at, a.status, a.created_at`

func (r *Repository) Get(ctx context.Context, tenantID, id string) (domain.Activity, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var a domain.Activity
	err := q.QueryRow(ctx, "SELECT "+activityColumns+
		" FROM activities a WHERE a.tenant_id=$1 AND a.id=$2", tenantID, id).
		Scan(&a.ID, &a.TenantID, &a.Type, &a.Subject, &a.Body, &a.RelatedType,
			&a.RelatedID, &a.OwnerID, &a.DueAt, &a.CompletedAt, &a.Status, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, apperr.NotFound("hoạt động không tồn tại")
	}
	if err != nil {
		return a, apperr.Internal("đọc hoạt động thất bại", err)
	}
	return a, nil
}

func (r *Repository) Complete(ctx context.Context, tenantID, id string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE activities SET status='done', completed_at=now()
		WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	if err != nil {
		return apperr.Internal("hoàn thành hoạt động thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("hoạt động không tồn tại")
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, tenantID, id string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, "DELETE FROM activities WHERE tenant_id=$1 AND id=$2", tenantID, id)
	if err != nil {
		return apperr.Internal("xóa hoạt động thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("hoạt động không tồn tại")
	}
	return nil
}

func (r *Repository) ListViews(ctx context.Context, f application.Filter, page kernel.Page) (kernel.PageResult[application.ActivityView], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	where := `a.tenant_id=$1
		AND ($2='' OR a.owner_id=$2)
		AND ($3='' OR a.related_type=$3)
		AND ($4='' OR a.related_id=$4)
		AND ($5='' OR a.type=$5)
		AND ($6='' OR a.status=$6)`
	args := []any{f.TenantID, f.OwnerScope, f.RelatedType, f.RelatedID, f.Type, f.Status}
	var total int
	if err := q.QueryRow(ctx, "SELECT count(*) FROM activities a WHERE "+where, args...).Scan(&total); err != nil {
		return kernel.PageResult[application.ActivityView]{}, apperr.Internal("đếm hoạt động thất bại", err)
	}
	rows, err := q.Query(ctx, "SELECT "+activityColumns+`, COALESCE(u.full_name,''),
		COALESCE(
			(SELECT trim(c.first_name || ' ' || c.last_name) FROM contacts c WHERE a.related_type='contact' AND c.id=a.related_id AND c.tenant_id=a.tenant_id),
			(SELECT co.name FROM companies co WHERE a.related_type='company' AND co.id=a.related_id AND co.tenant_id=a.tenant_id),
			(SELECT trim(l.first_name || ' ' || l.last_name) FROM leads l WHERE a.related_type='lead' AND l.id=a.related_id AND l.tenant_id=a.tenant_id),
			(SELECT d.title FROM deals d WHERE a.related_type='deal' AND d.id=a.related_id AND d.tenant_id=a.tenant_id),
			(SELECT t.subject FROM tickets t WHERE a.related_type='ticket' AND t.id=a.related_id AND t.tenant_id=a.tenant_id),
			'')
		FROM activities a
		LEFT JOIN users u ON u.id=a.owner_id AND u.tenant_id=a.tenant_id
		WHERE `+where+`
		ORDER BY COALESCE(a.due_at, a.created_at) DESC LIMIT $7 OFFSET $8`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return kernel.PageResult[application.ActivityView]{}, apperr.Internal("liệt kê hoạt động thất bại", err)
	}
	defer rows.Close()
	items := []application.ActivityView{}
	for rows.Next() {
		var v application.ActivityView
		if err := rows.Scan(&v.ID, &v.TenantID, &v.Type, &v.Subject, &v.Body,
			&v.RelatedType, &v.RelatedID, &v.OwnerID, &v.DueAt, &v.CompletedAt,
			&v.Status, &v.CreatedAt, &v.OwnerName, &v.RelatedLabel); err != nil {
			return kernel.PageResult[application.ActivityView]{}, apperr.Internal("đọc hoạt động thất bại", err)
		}
		items = append(items, v)
	}
	return kernel.PageResult[application.ActivityView]{Items: items, Total: total, Page: page}, rows.Err()
}
