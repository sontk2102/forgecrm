// Package postgres is the PostgreSQL adapter for tenant settings/team.
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/tenant/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
)

type Repository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) Settings(ctx context.Context, tenantID string) (domain.Settings, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var settings domain.Settings
	err := q.QueryRow(ctx,
		"SELECT id, name, assignment_strategy FROM tenants WHERE id=$1", tenantID).
		Scan(&settings.TenantID, &settings.TenantName, &settings.AssignmentStrategy)
	if err != nil {
		return settings, apperr.Internal("đọc cấu hình tenant thất bại", err)
	}
	return settings, nil
}

func (r *Repository) UpdateAssignmentStrategy(ctx context.Context, tenantID, strategy string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx,
		"UPDATE tenants SET assignment_strategy=$2 WHERE id=$1", tenantID, strategy)
	if err != nil {
		return apperr.Internal("cập nhật cấu hình tenant thất bại", err)
	}
	return nil
}

func (r *Repository) Team(ctx context.Context, tenantID string) ([]domain.TeamMember, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT u.id, u.email, u.full_name, u.role, u.territory,
			(SELECT count(*) FROM leads l WHERE l.assigned_to=u.id AND l.tenant_id=u.tenant_id
				AND l.status IN ('new','working','qualified')),
			(SELECT count(*) FROM deals d WHERE d.owner_id=u.id AND d.tenant_id=u.tenant_id
				AND d.stage NOT IN ('won','lost')),
			(SELECT count(*) FROM tickets t WHERE t.assignee_id=u.id AND t.tenant_id=u.tenant_id
				AND t.status NOT IN ('resolved','closed'))
		FROM users u
		WHERE u.tenant_id=$1 AND u.active
		ORDER BY CASE u.role WHEN 'admin' THEN 0 WHEN 'manager' THEN 1
			WHEN 'sales' THEN 2 ELSE 3 END, u.full_name`, tenantID)
	if err != nil {
		return nil, apperr.Internal("liệt kê đội thất bại", err)
	}
	defer rows.Close()
	members := []domain.TeamMember{}
	for rows.Next() {
		var member domain.TeamMember
		if err := rows.Scan(&member.ID, &member.Email, &member.FullName,
			&member.Role, &member.Territory, &member.OpenLeads,
			&member.OpenDeals, &member.OpenTickets); err != nil {
			return nil, apperr.Internal("đọc thành viên thất bại", err)
		}
		members = append(members, member)
	}
	return members, rows.Err()
}
