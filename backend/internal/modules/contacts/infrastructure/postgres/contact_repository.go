package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/contacts/application"
	"forgecrm/internal/modules/contacts/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type ContactRepository struct{ pool *pgxpool.Pool }

func NewContactRepository(pool *pgxpool.Pool) *ContactRepository {
	return &ContactRepository{pool: pool}
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *ContactRepository) Create(ctx context.Context, c domain.Contact) error {
	tags, _ := json.Marshal(c.Tags)
	custom, _ := json.Marshal(c.CustomFields)
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO contacts (id, tenant_id, company_id, owner_id, first_name, last_name,
			email, phone, title, source, tags, custom_fields)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		c.ID, c.TenantID, nullable(c.CompanyID), nullable(c.OwnerID), c.FirstName,
		c.LastName, c.Email, c.Phone, c.Title, c.Source, tags, custom)
	return mapWriteError(err, "tạo liên hệ")
}

func (r *ContactRepository) Update(ctx context.Context, c domain.Contact) error {
	tags, _ := json.Marshal(c.Tags)
	custom, _ := json.Marshal(c.CustomFields)
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE contacts SET company_id=$3, owner_id=$4, first_name=$5, last_name=$6,
			email=$7, phone=$8, title=$9, source=$10, tags=$11, custom_fields=$12, updated_at=now()
		WHERE tenant_id=$1 AND id=$2`,
		c.TenantID, c.ID, nullable(c.CompanyID), nullable(c.OwnerID), c.FirstName,
		c.LastName, c.Email, c.Phone, c.Title, c.Source, tags, custom)
	if err != nil {
		return mapWriteError(err, "cập nhật liên hệ")
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("liên hệ không tồn tại")
	}
	return nil
}

func (r *ContactRepository) Delete(ctx context.Context, tenantID, id string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, "DELETE FROM contacts WHERE tenant_id=$1 AND id=$2", tenantID, id)
	if err != nil {
		return apperr.Internal("xóa liên hệ thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("liên hệ không tồn tại")
	}
	return nil
}

const contactViewColumns = `c.id, c.tenant_id, COALESCE(c.company_id,''), COALESCE(c.owner_id,''),
	c.first_name, c.last_name, c.email, c.phone, c.title, c.source, c.tags, c.custom_fields,
	c.created_at, c.updated_at, COALESCE(co.name,''), COALESCE(u.full_name,'')`

const contactViewFrom = `FROM contacts c
	LEFT JOIN companies co ON co.id = c.company_id AND co.tenant_id = c.tenant_id
	LEFT JOIN users u ON u.id = c.owner_id AND u.tenant_id = c.tenant_id`

func scanContactView(row pgx.Row) (application.ContactView, error) {
	var v application.ContactView
	var tags, custom []byte
	err := row.Scan(&v.ID, &v.TenantID, &v.CompanyID, &v.OwnerID, &v.FirstName,
		&v.LastName, &v.Email, &v.Phone, &v.Title, &v.Source, &tags, &custom,
		&v.CreatedAt, &v.UpdatedAt, &v.CompanyName, &v.OwnerName)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, apperr.NotFound("liên hệ không tồn tại")
	}
	if err != nil {
		return v, apperr.Internal("đọc liên hệ thất bại", err)
	}
	_ = json.Unmarshal(tags, &v.Tags)
	_ = json.Unmarshal(custom, &v.CustomFields)
	if v.Tags == nil {
		v.Tags = []string{}
	}
	if v.CustomFields == nil {
		v.CustomFields = map[string]any{}
	}
	return v, nil
}

func (r *ContactRepository) GetView(ctx context.Context, tenantID, id string) (application.ContactView, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	row := q.QueryRow(ctx, "SELECT "+contactViewColumns+" "+contactViewFrom+
		" WHERE c.tenant_id=$1 AND c.id=$2", tenantID, id)
	return scanContactView(row)
}

func (r *ContactRepository) ListViews(ctx context.Context, spec domain.ContactSpecification, page kernel.Page) (kernel.PageResult[application.ContactView], error) {
	where, args := translateSpec(spec)
	q := database.QuerierFromContext(ctx, r.pool)

	var total int
	if err := q.QueryRow(ctx, "SELECT count(*) FROM contacts c WHERE "+where, args...).Scan(&total); err != nil {
		return kernel.PageResult[application.ContactView]{}, apperr.Internal("đếm liên hệ thất bại", err)
	}
	listArgs := append(append([]any{}, args...), page.Size, page.Offset())
	rows, err := q.Query(ctx, "SELECT "+contactViewColumns+" "+contactViewFrom+
		" WHERE "+where+" ORDER BY c.created_at DESC LIMIT $"+
		fmt.Sprint(len(args)+1)+" OFFSET $"+fmt.Sprint(len(args)+2), listArgs...)
	if err != nil {
		return kernel.PageResult[application.ContactView]{}, apperr.Internal("liệt kê liên hệ thất bại", err)
	}
	defer rows.Close()
	items := []application.ContactView{}
	for rows.Next() {
		view, err := scanContactView(rows)
		if err != nil {
			return kernel.PageResult[application.ContactView]{}, err
		}
		items = append(items, view)
	}
	if err := rows.Err(); err != nil {
		return kernel.PageResult[application.ContactView]{}, apperr.Internal("đọc liên hệ thất bại", err)
	}
	return kernel.PageResult[application.ContactView]{Items: items, Total: total, Page: page}, nil
}

func (r *ContactRepository) FindDuplicate(ctx context.Context, tenantID, email, phone, excludeID string) (domain.Contact, bool, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	row := q.QueryRow(ctx, `
		SELECT id, first_name, last_name, email, phone FROM contacts
		WHERE tenant_id=$1 AND id <> $4
		  AND (($2 <> '' AND lower(email)=lower($2)) OR ($3 <> '' AND phone=$3))
		LIMIT 1`, tenantID, email, phone, excludeID)
	var c domain.Contact
	err := row.Scan(&c.ID, &c.FirstName, &c.LastName, &c.Email, &c.Phone)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Contact{}, false, nil
	}
	if err != nil {
		return domain.Contact{}, false, apperr.Internal("kiểm tra trùng liên hệ thất bại", err)
	}
	return c, true, nil
}

func mapWriteError(err error, action string) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return apperr.Conflict("dữ liệu đã tồn tại trong tenant (trùng email/số điện thoại)")
		case "23503":
			return apperr.Validation("dữ liệu liên kết không tồn tại trong tenant")
		}
	}
	return apperr.Internal(action+" thất bại", err)
}
