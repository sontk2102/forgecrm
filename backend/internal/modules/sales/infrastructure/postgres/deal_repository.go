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

type DealRepository struct{ pool *pgxpool.Pool }

func NewDealRepository(pool *pgxpool.Pool) *DealRepository {
	return &DealRepository{pool: pool}
}

func (r *DealRepository) Create(ctx context.Context, d domain.Deal) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO deals (id, tenant_id, company_id, contact_id, owner_id, title,
			stage, value, probability, expected_close_date, lost_reason, closed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		d.ID, d.TenantID, nullable(d.CompanyID), nullable(d.ContactID),
		nullable(d.OwnerID), d.Title, d.Stage, d.Value, d.Probability,
		d.ExpectedCloseDate, d.LostReason, d.ClosedAt)
	if err != nil {
		return apperr.Internal("tạo deal thất bại", err)
	}
	return nil
}

func (r *DealRepository) Update(ctx context.Context, d domain.Deal) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE deals SET company_id=$3, contact_id=$4, owner_id=$5, title=$6,
			stage=$7, value=$8, probability=$9, expected_close_date=$10,
			lost_reason=$11, closed_at=$12, updated_at=now()
		WHERE tenant_id=$1 AND id=$2`,
		d.TenantID, d.ID, nullable(d.CompanyID), nullable(d.ContactID),
		nullable(d.OwnerID), d.Title, d.Stage, d.Value, d.Probability,
		d.ExpectedCloseDate, d.LostReason, d.ClosedAt)
	if err != nil {
		return apperr.Internal("cập nhật deal thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("deal không tồn tại")
	}
	return nil
}

const dealColumns = `d.id, d.tenant_id, COALESCE(d.company_id,''), COALESCE(d.contact_id,''),
	COALESCE(d.owner_id,''), d.title, d.stage, d.value, d.probability,
	d.expected_close_date, d.lost_reason, d.closed_at, d.created_at, d.updated_at`

func scanDeal(row pgx.Row) (domain.Deal, error) {
	var d domain.Deal
	err := row.Scan(&d.ID, &d.TenantID, &d.CompanyID, &d.ContactID, &d.OwnerID,
		&d.Title, &d.Stage, &d.Value, &d.Probability, &d.ExpectedCloseDate,
		&d.LostReason, &d.ClosedAt, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, apperr.NotFound("deal không tồn tại")
	}
	if err != nil {
		return d, apperr.Internal("đọc deal thất bại", err)
	}
	return d, nil
}

func (r *DealRepository) Get(ctx context.Context, tenantID, id string) (domain.Deal, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanDeal(q.QueryRow(ctx,
		"SELECT "+dealColumns+" FROM deals d WHERE d.tenant_id=$1 AND d.id=$2", tenantID, id))
}

const dealViewFrom = `FROM deals d
	LEFT JOIN companies co ON co.id=d.company_id AND co.tenant_id=d.tenant_id
	LEFT JOIN contacts c ON c.id=d.contact_id AND c.tenant_id=d.tenant_id
	LEFT JOIN users u ON u.id=d.owner_id AND u.tenant_id=d.tenant_id`

const dealViewExtra = `, COALESCE(co.name,''), COALESCE(c.first_name || ' ' || c.last_name,''), COALESCE(u.full_name,'')`

func scanDealView(row pgx.Row) (application.DealView, error) {
	var v application.DealView
	err := row.Scan(&v.ID, &v.TenantID, &v.CompanyID, &v.ContactID, &v.OwnerID,
		&v.Title, &v.Stage, &v.Value, &v.Probability, &v.ExpectedCloseDate,
		&v.LostReason, &v.ClosedAt, &v.CreatedAt, &v.UpdatedAt,
		&v.CompanyName, &v.ContactName, &v.OwnerName)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, apperr.NotFound("deal không tồn tại")
	}
	if err != nil {
		return v, apperr.Internal("đọc deal thất bại", err)
	}
	v.ContactName = strings.TrimSpace(v.ContactName)
	return v, nil
}

func (r *DealRepository) GetView(ctx context.Context, tenantID, id string) (application.DealView, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanDealView(q.QueryRow(ctx,
		"SELECT "+dealColumns+dealViewExtra+" "+dealViewFrom+
			" WHERE d.tenant_id=$1 AND d.id=$2", tenantID, id))
}

func (r *DealRepository) ListViews(ctx context.Context, f application.DealFilter, page kernel.Page) (kernel.PageResult[application.DealView], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	pattern := ""
	if f.Search != "" {
		pattern = "%" + strings.ToLower(f.Search) + "%"
	}
	where := `d.tenant_id=$1
		AND ($2='' OR d.owner_id=$2)
		AND ($3='' OR d.stage=$3)
		AND ($4='' OR d.owner_id=$4)
		AND ($5='' OR lower(d.title) LIKE $5)`
	args := []any{f.TenantID, f.OwnerScope, f.Stage, f.OwnerID, pattern}
	var total int
	if err := q.QueryRow(ctx, "SELECT count(*) FROM deals d WHERE "+where, args...).Scan(&total); err != nil {
		return kernel.PageResult[application.DealView]{}, apperr.Internal("đếm deal thất bại", err)
	}
	rows, err := q.Query(ctx, "SELECT "+dealColumns+dealViewExtra+" "+dealViewFrom+
		" WHERE "+where+" ORDER BY d.updated_at DESC LIMIT $6 OFFSET $7",
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return kernel.PageResult[application.DealView]{}, apperr.Internal("liệt kê deal thất bại", err)
	}
	defer rows.Close()
	items := []application.DealView{}
	for rows.Next() {
		view, err := scanDealView(rows)
		if err != nil {
			return kernel.PageResult[application.DealView]{}, err
		}
		items = append(items, view)
	}
	return kernel.PageResult[application.DealView]{Items: items, Total: total, Page: page}, rows.Err()
}
