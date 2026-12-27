// Package postgres is the PostgreSQL adapter for tickets.
package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/support/application"
	"forgecrm/internal/modules/support/domain"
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

func (r *Repository) Create(ctx context.Context, t domain.Ticket) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO tickets (id, tenant_id, contact_id, company_id, subject,
			description, priority, status, assignee_id, sla_due_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		t.ID, t.TenantID, nullable(t.ContactID), nullable(t.CompanyID),
		t.Subject, t.Description, t.Priority, t.Status,
		nullable(t.AssigneeID), t.SLADueAt)
	if err != nil {
		return apperr.Internal("tạo ticket thất bại", err)
	}
	return nil
}

func (r *Repository) Update(ctx context.Context, t domain.Ticket) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE tickets SET contact_id=$3, company_id=$4, subject=$5, description=$6,
			priority=$7, status=$8, assignee_id=$9, sla_due_at=$10,
			resolved_at=$11, updated_at=now()
		WHERE tenant_id=$1 AND id=$2`,
		t.TenantID, t.ID, nullable(t.ContactID), nullable(t.CompanyID),
		t.Subject, t.Description, t.Priority, t.Status,
		nullable(t.AssigneeID), t.SLADueAt, t.ResolvedAt)
	if err != nil {
		return apperr.Internal("cập nhật ticket thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("ticket không tồn tại")
	}
	return nil
}

const ticketColumns = `t.id, t.tenant_id, COALESCE(t.contact_id,''), COALESCE(t.company_id,''),
	t.subject, t.description, t.priority, t.status, COALESCE(t.assignee_id,''),
	t.sla_due_at, t.resolved_at, t.created_at, t.updated_at`

func scanTicket(row pgx.Row) (domain.Ticket, error) {
	var t domain.Ticket
	err := row.Scan(&t.ID, &t.TenantID, &t.ContactID, &t.CompanyID, &t.Subject,
		&t.Description, &t.Priority, &t.Status, &t.AssigneeID, &t.SLADueAt,
		&t.ResolvedAt, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, apperr.NotFound("ticket không tồn tại")
	}
	if err != nil {
		return t, apperr.Internal("đọc ticket thất bại", err)
	}
	return t, nil
}

func (r *Repository) Get(ctx context.Context, tenantID, id string) (domain.Ticket, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanTicket(q.QueryRow(ctx,
		"SELECT "+ticketColumns+" FROM tickets t WHERE t.tenant_id=$1 AND t.id=$2",
		tenantID, id))
}

const ticketViewFrom = `FROM tickets t
	LEFT JOIN contacts c ON c.id=t.contact_id AND c.tenant_id=t.tenant_id
	LEFT JOIN users u ON u.id=t.assignee_id AND u.tenant_id=t.tenant_id`

const ticketViewExtra = `, COALESCE(trim(c.first_name || ' ' || c.last_name),''), COALESCE(u.full_name,'')`

func scanTicketView(row pgx.Row) (application.TicketView, error) {
	var v application.TicketView
	err := row.Scan(&v.ID, &v.TenantID, &v.ContactID, &v.CompanyID, &v.Subject,
		&v.Description, &v.Priority, &v.Status, &v.AssigneeID, &v.SLADueAt,
		&v.ResolvedAt, &v.CreatedAt, &v.UpdatedAt, &v.ContactName, &v.AssigneeName)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, apperr.NotFound("ticket không tồn tại")
	}
	if err != nil {
		return v, apperr.Internal("đọc ticket thất bại", err)
	}
	v.ContactName = strings.TrimSpace(v.ContactName)
	return v, nil
}

func (r *Repository) GetView(ctx context.Context, tenantID, id string) (application.TicketView, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanTicketView(q.QueryRow(ctx,
		"SELECT "+ticketColumns+ticketViewExtra+" "+ticketViewFrom+
			" WHERE t.tenant_id=$1 AND t.id=$2", tenantID, id))
}

func (r *Repository) ListViews(ctx context.Context, f application.Filter, page kernel.Page) (kernel.PageResult[application.TicketView], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	pattern := ""
	if f.Search != "" {
		pattern = "%" + strings.ToLower(f.Search) + "%"
	}
	where := `t.tenant_id=$1
		AND ($2='' OR t.assignee_id=$2 OR t.assignee_id IS NULL)
		AND ($3='' OR t.status=$3)
		AND ($4='' OR t.priority=$4)
		AND ($5='' OR t.assignee_id=$5)
		AND ($6='' OR lower(t.subject) LIKE $6 OR lower(t.description) LIKE $6)`
	args := []any{f.TenantID, f.AssigneeScope, f.Status, f.Priority, f.AssigneeID, pattern}
	var total int
	if err := q.QueryRow(ctx, "SELECT count(*) FROM tickets t WHERE "+where, args...).Scan(&total); err != nil {
		return kernel.PageResult[application.TicketView]{}, apperr.Internal("đếm ticket thất bại", err)
	}
	rows, err := q.Query(ctx, "SELECT "+ticketColumns+ticketViewExtra+" "+ticketViewFrom+
		" WHERE "+where+" ORDER BY t.sla_due_at ASC NULLS LAST, t.created_at DESC LIMIT $7 OFFSET $8",
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return kernel.PageResult[application.TicketView]{}, apperr.Internal("liệt kê ticket thất bại", err)
	}
	defer rows.Close()
	items := []application.TicketView{}
	for rows.Next() {
		view, err := scanTicketView(rows)
		if err != nil {
			return kernel.PageResult[application.TicketView]{}, err
		}
		items = append(items, view)
	}
	return kernel.PageResult[application.TicketView]{Items: items, Total: total, Page: page}, rows.Err()
}
