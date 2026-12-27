// Package http is the REST transport for automation.
package http

import (
	"log/slog"
	"net/http"
	"time"

	"forgecrm/internal/modules/automation/application"
	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/platform/httpserver"
	"forgecrm/internal/shared/kernel"
)

type Handlers struct {
	service *application.Service
	log     *slog.Logger
}

func NewHandlers(service *application.Service, log *slog.Logger) *Handlers {
	return &Handlers{service: service, log: log}
}

type ruleRequest struct {
	Name              string         `json:"name"`
	Trigger           string         `json:"trigger"`
	ConditionField    string         `json:"condition_field"`
	ConditionOperator string         `json:"condition_operator"`
	ConditionValue    string         `json:"condition_value"`
	ActionType        string         `json:"action_type"`
	ActionConfig      map[string]any `json:"action_config"`
	Enabled           *bool          `json:"enabled"`
}

func (r ruleRequest) toDomain(id string) domain.Rule {
	enabled := true
	if r.Enabled != nil {
		enabled = *r.Enabled
	}
	return domain.Rule{
		ID: id, Name: r.Name, Trigger: r.Trigger,
		ConditionField: r.ConditionField, ConditionOperator: r.ConditionOperator,
		ConditionValue: r.ConditionValue, ActionType: r.ActionType,
		ActionConfig: r.ActionConfig, Enabled: enabled,
	}
}

type ruleResponse struct {
	ID                string         `json:"id"`
	Name              string         `json:"name"`
	Trigger           string         `json:"trigger"`
	ConditionField    string         `json:"condition_field"`
	ConditionOperator string         `json:"condition_operator"`
	ConditionValue    string         `json:"condition_value"`
	ActionType        string         `json:"action_type"`
	ActionConfig      map[string]any `json:"action_config"`
	Enabled           bool           `json:"enabled"`
	CreatedAt         time.Time      `json:"created_at"`
}

func toRuleResponse(rule domain.Rule) ruleResponse {
	return ruleResponse{
		ID: rule.ID, Name: rule.Name, Trigger: rule.Trigger,
		ConditionField: rule.ConditionField, ConditionOperator: rule.ConditionOperator,
		ConditionValue: rule.ConditionValue, ActionType: rule.ActionType,
		ActionConfig: rule.ActionConfig, Enabled: rule.Enabled, CreatedAt: rule.CreatedAt,
	}
}

func (h *Handlers) ListRules(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	rules, err := h.service.ListRules(r.Context(), actor)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	items := make([]ruleResponse, 0, len(rules))
	for _, rule := range rules {
		items = append(items, toRuleResponse(rule))
	}
	httpserver.WriteData(w, http.StatusOK, items)
}

func (h *Handlers) CreateRule(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decode(w, r)
	if !ok {
		return
	}
	rule, err := h.service.CreateRule(r.Context(), actor, req.toDomain(""))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusCreated, toRuleResponse(rule))
}

func (h *Handlers) UpdateRule(w http.ResponseWriter, r *http.Request) {
	actor, req, ok := h.decode(w, r)
	if !ok {
		return
	}
	rule, err := h.service.UpdateRule(r.Context(), actor, req.toDomain(r.PathValue("id")))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toRuleResponse(rule))
}

func (h *Handlers) ToggleRule(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	rule, err := h.service.ToggleRule(r.Context(), actor, r.PathValue("id"), req.Enabled)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	httpserver.WriteData(w, http.StatusOK, toRuleResponse(rule))
}

type executionResponse struct {
	ID        string    `json:"id"`
	RuleID    string    `json:"rule_id"`
	RuleName  string    `json:"rule_name"`
	EventType string    `json:"event_type"`
	Status    string    `json:"status"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *Handlers) ListExecutions(w http.ResponseWriter, r *http.Request) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	result, err := h.service.ListExecutions(r.Context(), actor, httpserver.PageFromQuery(r))
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return
	}
	items := make([]executionResponse, 0, len(result.Items))
	for _, e := range result.Items {
		items = append(items, executionResponse{
			ID: e.ID, RuleID: e.RuleID, RuleName: e.RuleName,
			EventType: e.EventType, Status: e.Status, Detail: e.Detail,
			CreatedAt: e.CreatedAt,
		})
	}
	httpserver.WritePage(w, kernel.PageResult[executionResponse]{
		Items: items, Total: result.Total, Page: result.Page,
	})
}

func (h *Handlers) decode(w http.ResponseWriter, r *http.Request) (kernel.Actor, ruleRequest, bool) {
	actor, err := httpserver.RequireActor(r)
	if err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, ruleRequest{}, false
	}
	var req ruleRequest
	if err := httpserver.DecodeJSON(r, &req); err != nil {
		httpserver.WriteError(w, r, h.log, err)
		return actor, req, false
	}
	return actor, req, true
}
