package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/kernel"
)

type ExecutionRepository struct{ pool *pgxpool.Pool }

func NewExecutionRepository(pool *pgxpool.Pool) *ExecutionRepository {
	return &ExecutionRepository{pool: pool}
}

// Record relies on UNIQUE(rule_id, event_id): duplicate delivery inserts
// nothing and reports inserted=false.
func (r *ExecutionRepository) Record(ctx context.Context, e domain.Execution) (bool, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		INSERT INTO automation_executions (id, tenant_id, rule_id, event_id, event_type, status, detail)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (rule_id, event_id) DO NOTHING`,
		e.ID, e.TenantID, e.RuleID, e.EventID, e.EventType, e.Status, e.Detail)
	if err != nil {
		return false, apperr.Internal("ghi execution thất bại", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *ExecutionRepository) UpdateResult(ctx context.Context, executionID, status, detail string) error {
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx,
		"UPDATE automation_executions SET status=$2, detail=$3 WHERE id=$1",
		executionID, status, detail)
	if err != nil {
		return apperr.Internal("cập nhật execution thất bại", err)
	}
	return nil
}

func (r *ExecutionRepository) List(ctx context.Context, tenantID string, page kernel.Page) (kernel.PageResult[domain.Execution], error) {
	q := database.QuerierFromContext(ctx, r.pool)
	var total int
	if err := q.QueryRow(ctx,
		"SELECT count(*) FROM automation_executions WHERE tenant_id=$1", tenantID).Scan(&total); err != nil {
		return kernel.PageResult[domain.Execution]{}, apperr.Internal("đếm execution thất bại", err)
	}
	rows, err := q.Query(ctx, `
		SELECT e.id, e.tenant_id, e.rule_id, COALESCE(r.name,''), e.event_id,
			e.event_type, e.status, e.detail, e.created_at
		FROM automation_executions e
		LEFT JOIN automation_rules r ON r.id=e.rule_id
		WHERE e.tenant_id=$1 ORDER BY e.created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, page.Size, page.Offset())
	if err != nil {
		return kernel.PageResult[domain.Execution]{}, apperr.Internal("liệt kê execution thất bại", err)
	}
	defer rows.Close()
	items := []domain.Execution{}
	for rows.Next() {
		var e domain.Execution
		if err := rows.Scan(&e.ID, &e.TenantID, &e.RuleID, &e.RuleName, &e.EventID,
			&e.EventType, &e.Status, &e.Detail, &e.CreatedAt); err != nil {
			return kernel.PageResult[domain.Execution]{}, apperr.Internal("đọc execution thất bại", err)
		}
		items = append(items, e)
	}
	return kernel.PageResult[domain.Execution]{Items: items, Total: total, Page: page}, rows.Err()
}
