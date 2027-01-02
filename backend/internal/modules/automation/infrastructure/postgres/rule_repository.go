// Package postgres is the PostgreSQL adapter for automation.
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/platform/database"
	"forgecrm/internal/shared/apperr"
)

type RuleRepository struct{ pool *pgxpool.Pool }

func NewRuleRepository(pool *pgxpool.Pool) *RuleRepository {
	return &RuleRepository{pool: pool}
}

func (r *RuleRepository) Create(ctx context.Context, rule domain.Rule) error {
	config, _ := json.Marshal(rule.ActionConfig)
	q := database.QuerierFromContext(ctx, r.pool)
	_, err := q.Exec(ctx, `
		INSERT INTO automation_rules (id, tenant_id, name, trigger, condition_field,
			condition_operator, condition_value, action_type, action_config, enabled)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		rule.ID, rule.TenantID, rule.Name, rule.Trigger, rule.ConditionField,
		rule.ConditionOperator, rule.ConditionValue, rule.ActionType, config, rule.Enabled)
	if err != nil {
		return apperr.Internal("tạo rule thất bại", err)
	}
	return nil
}

func (r *RuleRepository) Update(ctx context.Context, rule domain.Rule) error {
	config, _ := json.Marshal(rule.ActionConfig)
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx, `
		UPDATE automation_rules SET name=$3, trigger=$4, condition_field=$5,
			condition_operator=$6, condition_value=$7, action_type=$8,
			action_config=$9, enabled=$10, updated_at=now()
		WHERE tenant_id=$1 AND id=$2`,
		rule.TenantID, rule.ID, rule.Name, rule.Trigger, rule.ConditionField,
		rule.ConditionOperator, rule.ConditionValue, rule.ActionType, config, rule.Enabled)
	if err != nil {
		return apperr.Internal("cập nhật rule thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("rule không tồn tại")
	}
	return nil
}

const ruleColumns = `id, tenant_id, name, trigger, condition_field, condition_operator,
	condition_value, action_type, action_config, enabled, created_at, updated_at`

func scanRule(row pgx.Row) (domain.Rule, error) {
	var rule domain.Rule
	var config []byte
	err := row.Scan(&rule.ID, &rule.TenantID, &rule.Name, &rule.Trigger,
		&rule.ConditionField, &rule.ConditionOperator, &rule.ConditionValue,
		&rule.ActionType, &config, &rule.Enabled, &rule.CreatedAt, &rule.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return rule, apperr.NotFound("rule không tồn tại")
	}
	if err != nil {
		return rule, apperr.Internal("đọc rule thất bại", err)
	}
	_ = json.Unmarshal(config, &rule.ActionConfig)
	if rule.ActionConfig == nil {
		rule.ActionConfig = map[string]any{}
	}
	return rule, nil
}

func (r *RuleRepository) Get(ctx context.Context, tenantID, id string) (domain.Rule, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	return scanRule(q.QueryRow(ctx,
		"SELECT "+ruleColumns+" FROM automation_rules WHERE tenant_id=$1 AND id=$2",
		tenantID, id))
}

func (r *RuleRepository) List(ctx context.Context, tenantID string) ([]domain.Rule, error) {
	return r.queryRules(ctx,
		"SELECT "+ruleColumns+" FROM automation_rules WHERE tenant_id=$1 ORDER BY created_at DESC",
		tenantID)
}

func (r *RuleRepository) ListEnabledByTrigger(ctx context.Context, tenantID, trigger string) ([]domain.Rule, error) {
	return r.queryRules(ctx,
		"SELECT "+ruleColumns+" FROM automation_rules WHERE tenant_id=$1 AND trigger=$2 AND enabled ORDER BY created_at",
		tenantID, trigger)
}

func (r *RuleRepository) queryRules(ctx context.Context, sql string, args ...any) ([]domain.Rule, error) {
	q := database.QuerierFromContext(ctx, r.pool)
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, apperr.Internal("liệt kê rule thất bại", err)
	}
	defer rows.Close()
	rules := []domain.Rule{}
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *RuleRepository) SetEnabled(ctx context.Context, tenantID, id string, enabled bool) error {
	q := database.QuerierFromContext(ctx, r.pool)
	tag, err := q.Exec(ctx,
		"UPDATE automation_rules SET enabled=$3, updated_at=now() WHERE tenant_id=$1 AND id=$2",
		tenantID, id, enabled)
	if err != nil {
		return apperr.Internal("bật/tắt rule thất bại", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("rule không tồn tại")
	}
	return nil
}
