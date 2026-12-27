package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/contacts/application"
	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type CompanyRepository struct{ pool *pgxpool.Pool }

func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

func (r *CompanyRepository) Create(ctx context.Context, c domain.Company) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO companies (id, tenant_id, owner_id, name, industry, website, phone, email, address, city)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		c.ID, c.TenantID, nullable(c.OwnerID), c.Name, c.Industry, c.Website,
		c.Phone, c.Email, c.Address, c.City)
	return mapWriteError(err, "tạo công ty")
}

func (r *CompanyRepository) Update(ctx context.Context, c domain.Company) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE companies SET owner_id=$3, name=$4, industry=$5, website=$6, phone=$7,
			email=$8, address=$9, city=$10, updated_at=now()
		WHERE tenant_id=$1 AND id=$2`,
		c.TenantID, c.ID, nullable(c.OwnerID), c.Name, c.Industry, c.Website,
		c.Phone, c.Email, c.Address, c.City)
	if err != nil {
		return mapWriteError(err, "cập nhật công ty")
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("công ty không tồn tại")
	}
	return nil
}

func (r *CompanyRepository) Delete(ctx context.Context, tenantID, id string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, "DELETE FROM companies WHERE tenant_id=$1 AND id=$2", tenantID, id)
	if err != nil {
		return apperr.Internal("xóa công ty thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("công ty không tồn tại")
	}
	return nil
}

const companyViewQuery = `
	SELECT co.id, co.tenant_id, COALESCE(co.owner_id,''), co.name, co.industry,
		co.website, co.phone, co.email, co.address, co.city, co.created_at, co.updated_at,
		COALESCE(u.full_name,''),
		(SELECT count(*) FROM contacts c WHERE c.company_id=co.id AND c.tenant_id=co.tenant_id),
		(SELECT count(*) FROM deals d WHERE d.company_id=co.id AND d.tenant_id=co.tenant_id)
	FROM companies co
	LEFT JOIN users u ON u.id = co.owner_id AND u.tenant_id = co.tenant_id`

func scanCompanyView(row pgx.Row) (application.CompanyView, error) {
	var v application.CompanyView
	err := row.Scan(&v.ID, &v.TenantID, &v.OwnerID, &v.Name, &v.Industry,
		&v.Website, &v.Phone, &v.Email, &v.Address, &v.City, &v.CreatedAt,
		&v.UpdatedAt, &v.OwnerName, &v.ContactCount, &v.DealCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, apperr.NotFound("công ty không tồn tại")
	}
	if err != nil {
		return v, apperr.Internal("đọc công ty thất bại", err)
	}
	return v, nil
}

func (r *CompanyRepository) GetView(ctx context.Context, tenantID, id string) (application.CompanyView, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanCompanyView(q.QueryRow(ctx, companyViewQuery+
		" WHERE co.tenant_id=$1 AND co.id=$2", tenantID, id))
}

func (r *CompanyRepository) ListViews(ctx context.Context, tenantID, ownerScopeID, query string, page kernel.Page) (kernel.PageResult[application.CompanyView], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	where := "co.tenant_id=$1 AND ($2='' OR co.owner_id=$2) AND ($3='' OR lower(co.name) LIKE $3 OR lower(co.industry) LIKE $3)"
	pattern := ""
	if query != "" {
		pattern = "%" + strings.ToLower(query) + "%"
	}
	var total int
	if err := q.QueryRow(ctx, "SELECT count(*) FROM companies co WHERE "+where,
		tenantID, ownerScopeID, pattern).Scan(&total); err != nil {
		return kernel.PageResult[application.CompanyView]{}, apperr.Internal("đếm công ty thất bại", err)
	}
	rows, err := q.Query(ctx, companyViewQuery+" WHERE "+where+
		" ORDER BY co.created_at DESC LIMIT $4 OFFSET $5",
		tenantID, ownerScopeID, pattern, page.Size, page.Offset())
	if err != nil {
		return kernel.PageResult[application.CompanyView]{}, apperr.Internal("liệt kê công ty thất bại", err)
	}
	defer rows.Close()
	items := []application.CompanyView{}
	for rows.Next() {
		view, err := scanCompanyView(rows)
		if err != nil {
			return kernel.PageResult[application.CompanyView]{}, err
		}
		items = append(items, view)
	}
	return kernel.PageResult[application.CompanyView]{Items: items, Total: total, Page: page}, rows.Err()
}

func (r *CompanyRepository) FindByName(ctx context.Context, tenantID, name string) (domain.Company, bool, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var c domain.Company
	err := q.QueryRow(ctx, `
		SELECT id, tenant_id, COALESCE(owner_id,''), name FROM companies
		WHERE tenant_id=$1 AND lower(name)=lower($2) LIMIT 1`, tenantID, name).
		Scan(&c.ID, &c.TenantID, &c.OwnerID, &c.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Company{}, false, nil
	}
	if err != nil {
		return domain.Company{}, false, apperr.Internal("tìm công ty thất bại", err)
	}
	return c, true, nil
}

func (r *CompanyRepository) ListContacts(ctx context.Context, tenantID, companyID string) ([]application.ContactView, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, "SELECT "+contactViewColumns+" "+contactViewFrom+
		" WHERE c.tenant_id=$1 AND c.company_id=$2 ORDER BY c.created_at DESC LIMIT 100",
		tenantID, companyID)
	if err != nil {
		return nil, apperr.Internal("liệt kê liên hệ của công ty thất bại", err)
	}
	defer rows.Close()
	items := []application.ContactView{}
	for rows.Next() {
		view, err := scanContactView(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, view)
	}
	return items, rows.Err()
}

func (r *CompanyRepository) ListDeals(ctx context.Context, tenantID, companyID string) ([]application.DealSummary, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT d.id, d.title, d.stage, d.value, COALESCE(u.full_name,'')
		FROM deals d LEFT JOIN users u ON u.id=d.owner_id AND u.tenant_id=d.tenant_id
		WHERE d.tenant_id=$1 AND d.company_id=$2 ORDER BY d.updated_at DESC LIMIT 100`,
		tenantID, companyID)
	if err != nil {
		return nil, apperr.Internal("liệt kê deal của công ty thất bại", err)
	}
	defer rows.Close()
	items := []application.DealSummary{}
	for rows.Next() {
		var d application.DealSummary
		if err := rows.Scan(&d.ID, &d.Title, &d.Stage, &d.Value, &d.OwnerName); err != nil {
			return nil, apperr.Internal("đọc deal thất bại", err)
		}
		items = append(items, d)
	}
	return items, rows.Err()
}
