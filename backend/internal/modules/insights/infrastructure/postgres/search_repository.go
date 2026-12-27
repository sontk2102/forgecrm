package postgres

import (
	"context"
	"strings"

	"forgecrm/internal/modules/insights/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

// Search runs tenant-scoped ILIKE queries per entity. At larger scale this
// adapter is replaced by OpenSearch fed from the outbox (see ARCHITECTURE).
func (r *Repository) Search(ctx context.Context, actor kernel.Actor, query string) (domain.SearchResults, error) {
	pattern := "%" + strings.ToLower(query) + "%"
	ownerScope, assigneeScope := scope(actor)
	results := domain.SearchResults{
		Contacts: []domain.SearchHit{}, Companies: []domain.SearchHit{},
		Leads: []domain.SearchHit{}, Deals: []domain.SearchHit{},
		Tickets: []domain.SearchHit{},
	}
	var err error
	results.Contacts, err = r.searchHits(ctx, `
		SELECT id, trim(first_name || ' ' || last_name), email FROM contacts
		WHERE tenant_id=$1 AND ($2='' OR owner_id=$2)
			AND (lower(first_name || ' ' || last_name) LIKE $3 OR lower(email) LIKE $3 OR phone LIKE $3)
		ORDER BY created_at DESC LIMIT 10`, actor.TenantID, ownerScope, pattern)
	if err != nil {
		return results, err
	}
	results.Companies, err = r.searchHits(ctx, `
		SELECT id, name, industry FROM companies
		WHERE tenant_id=$1 AND ($2='' OR owner_id=$2) AND lower(name) LIKE $3
		ORDER BY created_at DESC LIMIT 10`, actor.TenantID, ownerScope, pattern)
	if err != nil {
		return results, err
	}
	if actor.Role != kernel.RoleSupport {
		results.Leads, err = r.searchHits(ctx, `
			SELECT id, trim(first_name || ' ' || last_name), email FROM leads
			WHERE tenant_id=$1 AND ($2='' OR assigned_to=$2)
				AND (lower(first_name || ' ' || last_name) LIKE $3 OR lower(email) LIKE $3 OR lower(company_name) LIKE $3)
			ORDER BY created_at DESC LIMIT 10`, actor.TenantID, ownerScope, pattern)
		if err != nil {
			return results, err
		}
		results.Deals, err = r.searchHits(ctx, `
			SELECT id, title, stage FROM deals
			WHERE tenant_id=$1 AND ($2='' OR owner_id=$2) AND lower(title) LIKE $3
			ORDER BY updated_at DESC LIMIT 10`, actor.TenantID, ownerScope, pattern)
		if err != nil {
			return results, err
		}
	}
	results.Tickets, err = r.searchHits(ctx, `
		SELECT id, subject, status FROM tickets
		WHERE tenant_id=$1 AND ($2='' OR assignee_id=$2 OR assignee_id IS NULL)
			AND lower(subject) LIKE $3
		ORDER BY created_at DESC LIMIT 10`, actor.TenantID, assigneeScope, pattern)
	return results, err
}

func (r *Repository) searchHits(ctx context.Context, sql string, args ...any) ([]domain.SearchHit, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, apperr.Internal("tìm kiếm thất bại", err)
	}
	defer rows.Close()
	hits := []domain.SearchHit{}
	for rows.Next() {
		var hit domain.SearchHit
		if err := rows.Scan(&hit.ID, &hit.Label, &hit.Sublabel); err != nil {
			return nil, apperr.Internal("đọc kết quả tìm kiếm thất bại", err)
		}
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}

func (r *Repository) AuditLogs(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.AuditEntry], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var total int
	if err := q.QueryRow(ctx,
		"SELECT count(*) FROM audit_logs WHERE tenant_id=$1", tenantID).Scan(&total); err != nil {
		return kernel.PageResult[domain.AuditEntry]{}, apperr.Internal("đếm audit log thất bại", err)
	}
	rows, err := q.Query(ctx, `
		SELECT a.id, COALESCE(u.full_name,''), a.action, a.entity_type,
			a.entity_id, a.detail, a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id=a.actor_id AND u.tenant_id=a.tenant_id
		WHERE a.tenant_id=$1 ORDER BY a.created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, page.Size, page.Offset())
	if err != nil {
		return kernel.PageResult[domain.AuditEntry]{}, apperr.Internal("liệt kê audit log thất bại", err)
	}
	defer rows.Close()
	items := []domain.AuditEntry{}
	for rows.Next() {
		var entry domain.AuditEntry
		if err := rows.Scan(&entry.ID, &entry.ActorName, &entry.Action,
			&entry.EntityType, &entry.EntityID, &entry.Detail, &entry.CreatedAt); err != nil {
			return kernel.PageResult[domain.AuditEntry]{}, apperr.Internal("đọc audit log thất bại", err)
		}
		items = append(items, entry)
	}
	return kernel.PageResult[domain.AuditEntry]{Items: items, Total: total, Page: page}, rows.Err()
}

func (r *Repository) Outbox(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.OutboxEntry], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var total int
	if err := q.QueryRow(ctx,
		"SELECT count(*) FROM outbox_events WHERE tenant_id=$1", tenantID).Scan(&total); err != nil {
		return kernel.PageResult[domain.OutboxEntry]{}, apperr.Internal("đếm outbox thất bại", err)
	}
	rows, err := q.Query(ctx, `
		SELECT id, event_type, aggregate_type, aggregate_id, status, attempts,
			created_at, processed_at
		FROM outbox_events WHERE tenant_id=$1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, page.Size, page.Offset())
	if err != nil {
		return kernel.PageResult[domain.OutboxEntry]{}, apperr.Internal("liệt kê outbox thất bại", err)
	}
	defer rows.Close()
	items := []domain.OutboxEntry{}
	for rows.Next() {
		var entry domain.OutboxEntry
		if err := rows.Scan(&entry.ID, &entry.EventType, &entry.AggregateType,
			&entry.AggregateID, &entry.Status, &entry.Attempts,
			&entry.CreatedAt, &entry.ProcessedAt); err != nil {
			return kernel.PageResult[domain.OutboxEntry]{}, apperr.Internal("đọc outbox thất bại", err)
		}
		items = append(items, entry)
	}
	return kernel.PageResult[domain.OutboxEntry]{Items: items, Total: total, Page: page}, rows.Err()
}
