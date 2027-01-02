package application

import (
	"context"
	"fmt"
	"strings"

	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/shared/apperr"
	"forgecrm/internal/shared/event"
)

// Action is one automation effect. The Factory pattern maps the stored
// action_type + config to a concrete action, keeping the engine closed for
// modification when new action types appear.
type Action interface {
	Execute(ctx context.Context, evt event.Event, effects ActionEffects) (string, error)
}

func NewAction(rule domain.Rule) (Action, error) {
	switch rule.ActionType {
	case "create_task":
		return CreateTaskAction{Title: configString(rule, "title", "Việc tự động từ automation")}, nil
	case "send_email":
		return SendEmailAction{
			Subject: configString(rule, "subject", "ForgeCRM thông báo"),
			Body:    configString(rule, "body", ""),
		}, nil
	case "add_tag":
		tag := configString(rule, "tag", "")
		if tag == "" {
			return nil, apperr.Validation("action add_tag cần config.tag")
		}
		return AddTagAction{Tag: tag}, nil
	case "assign_owner":
		email := configString(rule, "owner_email", "")
		if email == "" {
			return nil, apperr.Validation("action assign_owner cần config.owner_email")
		}
		return AssignOwnerAction{OwnerEmail: email}, nil
	default:
		return nil, apperr.Validation("action không hỗ trợ: " + rule.ActionType)
	}
}

func configString(rule domain.Rule, key, fallback string) string {
	if value, ok := rule.ActionConfig[key].(string); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func payloadString(evt event.Event, keys ...string) string {
	for _, key := range keys {
		if value, ok := evt.Payload[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

// CreateTaskAction creates a follow-up task for the record owner.
type CreateTaskAction struct{ Title string }

func (a CreateTaskAction) Execute(ctx context.Context, evt event.Event, effects ActionEffects) (string, error) {
	ownerID := payloadString(evt, "assigned_to", "owner_id", "assignee_id")
	subject := a.Title
	if name := payloadString(evt, "full_name", "title", "subject"); name != "" {
		subject = fmt.Sprintf("%s: %s", a.Title, name)
	}
	if err := effects.CreateTask(ctx, evt.TenantID, ownerID, subject, evt.AggregateType, evt.AggregateID); err != nil {
		return "", err
	}
	return "đã tạo task: " + subject, nil
}

// SendEmailAction sends through the simulated email adapter.
type SendEmailAction struct {
	Subject string
	Body    string
}

func (a SendEmailAction) Execute(ctx context.Context, evt event.Event, effects ActionEffects) (string, error) {
	to := payloadString(evt, "email")
	if to == "" {
		return "bỏ qua: sự kiện không có email", nil
	}
	body := a.Body
	if body == "" {
		body = "Xin chào " + payloadString(evt, "full_name") + ", cảm ơn bạn đã quan tâm. Đội ngũ sẽ liên hệ sớm."
	}
	if err := effects.SendEmail(ctx, evt.TenantID, to, a.Subject, body); err != nil {
		return "", err
	}
	return "đã gửi email giả lập tới " + to, nil
}

// AddTagAction tags the contact behind the event.
type AddTagAction struct{ Tag string }

func (a AddTagAction) Execute(ctx context.Context, evt event.Event, effects ActionEffects) (string, error) {
	contactID := payloadString(evt, "contact_id")
	if evt.AggregateType == "contact" {
		contactID = evt.AggregateID
	}
	if contactID == "" {
		return "bỏ qua: sự kiện không gắn với liên hệ", nil
	}
	if err := effects.AddTagToContact(ctx, evt.TenantID, contactID, a.Tag); err != nil {
		return "", err
	}
	return "đã gắn tag " + a.Tag, nil
}

// AssignOwnerAction reassigns the aggregate to a configured user.
type AssignOwnerAction struct{ OwnerEmail string }

func (a AssignOwnerAction) Execute(ctx context.Context, evt event.Event, effects ActionEffects) (string, error) {
	name, err := effects.AssignOwner(ctx, evt.TenantID, evt.AggregateType, evt.AggregateID, a.OwnerEmail)
	if err != nil {
		return "", err
	}
	return "đã gán cho " + name, nil
}
