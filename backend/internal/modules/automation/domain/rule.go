// Package domain holds automation rules and their validation.
package domain

import (
	"strings"
	"time"

	"forgecrm/internal/shared/apperr"
)

var validTriggers = map[string]bool{
	"lead_created": true, "contact_created": true,
	"deal_stage_changed": true, "ticket_created": true,
}

var validActions = map[string]bool{
	"create_task": true, "send_email": true, "add_tag": true, "assign_owner": true,
}

var validOperators = map[string]bool{"eq": true, "contains": true, "gte": true}

type Rule struct {
	ID                string
	TenantID          string
	Name              string
	Trigger           string
	ConditionField    string
	ConditionOperator string
	ConditionValue    string
	ActionType        string
	ActionConfig      map[string]any
	Enabled           bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (r *Rule) Normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.ConditionField = strings.TrimSpace(r.ConditionField)
	r.ConditionValue = strings.TrimSpace(r.ConditionValue)
	if r.ConditionOperator == "" {
		r.ConditionOperator = "eq"
	}
	if r.ActionConfig == nil {
		r.ActionConfig = map[string]any{}
	}
}

func (r Rule) Validate() error {
	if r.Name == "" {
		return apperr.Validation("tên rule là bắt buộc")
	}
	if !validTriggers[r.Trigger] {
		return apperr.Validation("trigger không hợp lệ")
	}
	if !validActions[r.ActionType] {
		return apperr.Validation("action không hợp lệ")
	}
	if !validOperators[r.ConditionOperator] {
		return apperr.Validation("toán tử điều kiện không hợp lệ")
	}
	if r.ConditionField == "" && r.ConditionValue != "" {
		return apperr.Validation("điều kiện cần trường dữ liệu")
	}
	return nil
}

type Execution struct {
	ID        string
	TenantID  string
	RuleID    string
	RuleName  string
	EventID   string
	EventType string
	Status    string
	Detail    string
	CreatedAt time.Time
}
