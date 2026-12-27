// Package postgres is the read-side PostgreSQL adapter for insights.
// Dashboard aggregates respect the actor's data scope: sales see their own
// pipeline, support sees ticket load, admin/manager see the whole tenant.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/insights/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

// scope returns (ownerScope, assigneeScope): empty means whole tenant.
func scope(actor kernel.Actor) (string, string) {
	switch actor.Role {
	case kernel.RoleSales:
		return actor.UserID, actor.UserID
	case kernel.RoleSupport:
		return "", actor.UserID
	default:
		return "", ""
	}
}

func (r *Repository) Dashboard(ctx context.Context, actor kernel.Actor) (domain.Dashboard, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	ownerScope, assigneeScope := scope(actor)
	var dash domain.Dashboard
	err := q.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM contacts WHERE tenant_id=$1 AND ($2='' OR owner_id=$2)),
			(SELECT count(*) FROM leads WHERE tenant_id=$1 AND ($2='' OR assigned_to=$2) AND status <> 'converted'),
			(SELECT count(*) FROM deals WHERE tenant_id=$1 AND ($2='' OR owner_id=$2) AND stage NOT IN ('won','lost')),
			(SELECT COALESCE(sum(value),0) FROM deals WHERE tenant_id=$1 AND ($2='' OR owner_id=$2) AND stage NOT IN ('won','lost')),
			(SELECT COALESCE(sum(value),0) FROM deals WHERE tenant_id=$1 AND ($2='' OR owner_id=$2) AND stage='won'),
			(SELECT count(*) FROM tickets WHERE tenant_id=$1 AND ($3='' OR assignee_id=$3 OR assignee_id IS NULL) AND status NOT IN ('resolved','closed')),
			(SELECT count(*) FROM tickets WHERE tenant_id=$1 AND ($3='' OR assignee_id=$3 OR assignee_id IS NULL)
				AND status NOT IN ('resolved','closed') AND sla_due_at < now()),
			(SELECT count(*) FROM activities WHERE tenant_id=$1 AND ($2='' OR owner_id=$2)
				AND status='open' AND due_at::date <= CURRENT_DATE)`,
		actor.TenantID, ownerScope, assigneeScope).Scan(
		&dash.KPIs.Contacts, &dash.KPIs.Leads, &dash.KPIs.OpenDeals,
		&dash.KPIs.PipelineValue, &dash.KPIs.WonValue, &dash.KPIs.OpenTickets,
		&dash.KPIs.OverdueTickets, &dash.KPIs.TasksDueToday)
	if err != nil {
		return dash, apperr.Internal("đọc KPI dashboard thất bại", err)
	}

	dash.Funnel, err = r.funnel(ctx, actor.TenantID, ownerScope)
	if err != nil {
		return dash, err
	}
	dash.DueTasks, err = r.activities(ctx, actor.TenantID, ownerScope, true)
	if err != nil {
		return dash, err
	}
	dash.RecentActivities, err = r.activities(ctx, actor.TenantID, ownerScope, false)
	if err != nil {
		return dash, err
	}
	dash.SLATickets, err = r.slaTickets(ctx, actor.TenantID, assigneeScope)
	return dash, err
}

var stageOrder = []string{"new", "qualified", "proposal", "negotiation", "won", "lost"}

func (r *Repository) funnel(ctx context.Context, tenantID, ownerScope string) ([]domain.FunnelStage, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT stage, count(*), COALESCE(sum(value),0) FROM deals
		WHERE tenant_id=$1 AND ($2='' OR owner_id=$2)
		GROUP BY stage`, tenantID, ownerScope)
	if err != nil {
		return nil, apperr.Internal("đọc funnel thất bại", err)
	}
	defer rows.Close()
	byStage := map[string]domain.FunnelStage{}
	for rows.Next() {
		var stage domain.FunnelStage
		if err := rows.Scan(&stage.Stage, &stage.Count, &stage.Value); err != nil {
			return nil, apperr.Internal("đọc funnel thất bại", err)
		}
		byStage[stage.Stage] = stage
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("đọc funnel thất bại", err)
	}
	funnel := make([]domain.FunnelStage, 0, len(stageOrder))
	for _, name := range stageOrder {
		stage, ok := byStage[name]
		if !ok {
			stage = domain.FunnelStage{Stage: name}
		}
		funnel = append(funnel, stage)
	}
	return funnel, nil
}

func (r *Repository) activities(ctx context.Context, tenantID, ownerScope string, dueOnly bool) ([]domain.ActivityItem, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	where := "a.tenant_id=$1 AND ($2='' OR a.owner_id=$2)"
	order := "a.created_at DESC"
	if dueOnly {
		where += " AND a.status='open' AND a.due_at IS NOT NULL"
		order = "a.due_at ASC"
	}
	rows, err := q.Query(ctx, `
		SELECT a.id, a.type, a.subject, a.related_type, a.related_id,
			COALESCE(u.full_name,''), a.due_at, a.status, a.created_at
		FROM activities a
		LEFT JOIN users u ON u.id=a.owner_id AND u.tenant_id=a.tenant_id
		WHERE `+where+` ORDER BY `+order+` LIMIT 8`, tenantID, ownerScope)
	if err != nil {
		return nil, apperr.Internal("đọc hoạt động dashboard thất bại", err)
	}
	defer rows.Close()
	items := []domain.ActivityItem{}
	for rows.Next() {
		var item domain.ActivityItem
		if err := rows.Scan(&item.ID, &item.Type, &item.Subject, &item.RelatedType,
			&item.RelatedID, &item.OwnerName, &item.DueAt, &item.Status,
			&item.CreatedAt); err != nil {
			return nil, apperr.Internal("đọc hoạt động thất bại", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) slaTickets(ctx context.Context, tenantID, assigneeScope string) ([]domain.TicketItem, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT t.id, t.subject, t.priority, t.status, COALESCE(u.full_name,''),
			t.sla_due_at, (t.sla_due_at < now())
		FROM tickets t
		LEFT JOIN users u ON u.id=t.assignee_id AND u.tenant_id=t.tenant_id
		WHERE t.tenant_id=$1 AND ($2='' OR t.assignee_id=$2 OR t.assignee_id IS NULL)
			AND t.status NOT IN ('resolved','closed')
		ORDER BY t.sla_due_at ASC NULLS LAST LIMIT 8`, tenantID, assigneeScope)
	if err != nil {
		return nil, apperr.Internal("đọc ticket SLA thất bại", err)
	}
	defer rows.Close()
	items := []domain.TicketItem{}
	for rows.Next() {
		var item domain.TicketItem
		if err := rows.Scan(&item.ID, &item.Subject, &item.Priority, &item.Status,
			&item.AssigneeName, &item.SLADueAt, &item.Overdue); err != nil {
			return nil, apperr.Internal("đọc ticket thất bại", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
