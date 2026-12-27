package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
)

// AssignmentRepository feeds the assignment strategies with live load data.
type AssignmentRepository struct{ pool *pgxpool.Pool }

func NewAssignmentRepository(pool *pgxpool.Pool) *AssignmentRepository {
	return &AssignmentRepository{pool: pool}
}

func (r *AssignmentRepository) Candidates(ctx context.Context, tenantID string) ([]domain.Candidate, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, `
		SELECT u.id, u.full_name, u.territory,
			count(l.id) FILTER (WHERE l.status IN ('new','working','qualified')),
			count(l.id)
		FROM users u
		LEFT JOIN leads l ON l.assigned_to = u.id AND l.tenant_id = u.tenant_id
		WHERE u.tenant_id=$1 AND u.role='sales' AND u.active
		GROUP BY u.id, u.full_name, u.territory
		ORDER BY u.id`, tenantID)
	if err != nil {
		return nil, apperr.Internal("đọc danh sách sales thất bại", err)
	}
	defer rows.Close()
	candidates := []domain.Candidate{}
	for rows.Next() {
		var c domain.Candidate
		if err := rows.Scan(&c.UserID, &c.FullName, &c.Territory, &c.OpenLeads, &c.TotalLeads); err != nil {
			return nil, apperr.Internal("đọc ứng viên chia lead thất bại", err)
		}
		candidates = append(candidates, c)
	}
	return candidates, rows.Err()
}

func (r *AssignmentRepository) TenantStrategy(ctx context.Context, tenantID string) (string, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var strategy string
	err := q.QueryRow(ctx, "SELECT assignment_strategy FROM tenants WHERE id=$1", tenantID).Scan(&strategy)
	if err != nil {
		return "", apperr.Internal("đọc cấu hình tenant thất bại", err)
	}
	return strategy, nil
}
