// Package postgres is the PostgreSQL adapter for leads/deals.
package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/sales/application"
	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type LeadRepository struct{ pool *pgxpool.Pool }

func NewLeadRepository(pool *pgxpool.Pool) *LeadRepository {
	return &LeadRepository{pool: pool}
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *LeadRepository) Create(ctx context.Context, l domain.Lead) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO leads (id, tenant_id, first_name, last_name, email, phone,
			company_name, source, status, score, territory, assigned_to)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		l.ID, l.TenantID, l.FirstName, l.LastName, l.Email, l.Phone,
		l.CompanyName, l.Source, l.Status, l.Score, l.Territory, nullable(l.AssignedTo))
	if err != nil {
		return apperr.Internal("tạo lead thất bại", err)
	}
	return nil
}

func (r *LeadRepository) Update(ctx context.Context, l domain.Lead) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE leads SET first_name=$3, last_name=$4, email=$5, phone=$6,
			company_name=$7, source=$8, status=$9, score=$10, territory=$11,
			assigned_to=$12, updated_at=now()
		WHERE tenant_id=$1 AND id=$2`,
		l.TenantID, l.ID, l.FirstName, l.LastName, l.Email, l.Phone,
		l.CompanyName, l.Source, l.Status, l.Score, l.Territory, nullable(l.AssignedTo))
	if err != nil {
		return apperr.Internal("cập nhật lead thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("lead không tồn tại")
	}
	return nil
}

const leadColumns = `l.id, l.tenant_id, l.first_name, l.last_name, l.email, l.phone,
	l.company_name, l.source, l.status, l.score, l.territory,
	COALESCE(l.assigned_to,''), COALESCE(l.converted_contact_id,''),
	COALESCE(l.converted_deal_id,''), l.created_at, l.updated_at`

func scanLead(row pgx.Row) (domain.Lead, error) {
	var l domain.Lead
	err := row.Scan(&l.ID, &l.TenantID, &l.FirstName, &l.LastName, &l.Email,
		&l.Phone, &l.CompanyName, &l.Source, &l.Status, &l.Score, &l.Territory,
		&l.AssignedTo, &l.ConvertedContactID, &l.ConvertedDealID,
		&l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return l, apperr.NotFound("lead không tồn tại")
	}
	if err != nil {
		return l, apperr.Internal("đọc lead thất bại", err)
	}
	return l, nil
}

func (r *LeadRepository) Get(ctx context.Context, tenantID, id string) (domain.Lead, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanLead(q.QueryRow(ctx,
		"SELECT "+leadColumns+" FROM leads l WHERE l.tenant_id=$1 AND l.id=$2", tenantID, id))
}

func (r *LeadRepository) GetView(ctx context.Context, tenantID, id string) (application.LeadView, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	row := q.QueryRow(ctx, "SELECT "+leadColumns+`, COALESCE(u.full_name,'')
		FROM leads l LEFT JOIN users u ON u.id=l.assigned_to AND u.tenant_id=l.tenant_id
		WHERE l.tenant_id=$1 AND l.id=$2`, tenantID, id)
	return scanLeadView(row)
}

func scanLeadView(row pgx.Row) (application.LeadView, error) {
	var v application.LeadView
	err := row.Scan(&v.ID, &v.TenantID, &v.FirstName, &v.LastName, &v.Email,
		&v.Phone, &v.CompanyName, &v.Source, &v.Status, &v.Score, &v.Territory,
		&v.AssignedTo, &v.ConvertedContactID, &v.ConvertedDealID,
		&v.CreatedAt, &v.UpdatedAt, &v.AssignedName)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, apperr.NotFound("lead không tồn tại")
	}
	if err != nil {
		return v, apperr.Internal("đọc lead thất bại", err)
	}
	return v, nil
}

func (r *LeadRepository) ListViews(ctx context.Context, f application.LeadFilter, page kernel.Page) (kernel.PageResult[application.LeadView], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	pattern := ""
	if f.Search != "" {
		pattern = "%" + strings.ToLower(f.Search) + "%"
	}
	where := `l.tenant_id=$1
		AND ($2='' OR l.assigned_to=$2)
		AND ($3='' OR l.status=$3)
		AND ($4='' OR l.source=$4)
		AND ($5='' OR l.assigned_to=$5)
		AND ($6='' OR lower(l.first_name || ' ' || l.last_name) LIKE $6
			OR lower(l.email) LIKE $6 OR l.phone LIKE $6 OR lower(l.company_name) LIKE $6)`
	args := []any{f.TenantID, f.OwnerScope, f.Status, f.Source, f.AssignedTo, pattern}
	var total int
	if err := q.QueryRow(ctx, "SELECT count(*) FROM leads l WHERE "+where, args...).Scan(&total); err != nil {
		return kernel.PageResult[application.LeadView]{}, apperr.Internal("đếm lead thất bại", err)
	}
	rows, err := q.Query(ctx, "SELECT "+leadColumns+`, COALESCE(u.full_name,'')
		FROM leads l LEFT JOIN users u ON u.id=l.assigned_to AND u.tenant_id=l.tenant_id
		WHERE `+where+` ORDER BY l.created_at DESC LIMIT $7 OFFSET $8`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return kernel.PageResult[application.LeadView]{}, apperr.Internal("liệt kê lead thất bại", err)
	}
	defer rows.Close()
	items := []application.LeadView{}
	for rows.Next() {
		view, err := scanLeadView(rows)
		if err != nil {
			return kernel.PageResult[application.LeadView]{}, err
		}
		items = append(items, view)
	}
	return kernel.PageResult[application.LeadView]{Items: items, Total: total, Page: page}, rows.Err()
}

func (r *LeadRepository) FindDuplicate(ctx context.Context, tenantID, email, phone, excludeID string) (domain.Lead, bool, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	lead, err := scanLead(q.QueryRow(ctx, "SELECT "+leadColumns+`
		FROM leads l WHERE l.tenant_id=$1 AND l.id <> $4 AND l.status <> 'converted'
		  AND (($2 <> '' AND lower(l.email)=lower($2)) OR ($3 <> '' AND l.phone=$3))
		LIMIT 1`, tenantID, email, phone, excludeID))
	if err != nil {
		var appErr *apperr.Error
		if errors.As(err, &appErr) && appErr.Kind == apperr.KindNotFound {
			return domain.Lead{}, false, nil
		}
		return domain.Lead{}, false, err
	}
	return lead, true, nil
}

func (r *LeadRepository) MarkConverted(ctx context.Context, tenantID, leadID, contactID, dealID string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE leads SET status='converted', converted_contact_id=$3,
			converted_deal_id=$4, updated_at=now()
		WHERE tenant_id=$1 AND id=$2 AND status <> 'converted'`,
		tenantID, leadID, contactID, dealID)
	if err != nil {
		return apperr.Internal("đánh dấu lead đã chuyển đổi thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.Conflict("lead đã được chuyển đổi trước đó")
	}
	return nil
}
