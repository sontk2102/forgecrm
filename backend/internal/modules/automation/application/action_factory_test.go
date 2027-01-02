package application

import (
	"context"
	"testing"

	"forgecrm/internal/modules/automation/domain"
	"forgecrm/internal/shared/event"
)

type fakeEffects struct {
	tasks  []string
	emails []string
	tags   []string
	assign []string
}

func (f *fakeEffects) CreateTask(_ context.Context, _, _, subject, _, _ string) error {
	f.tasks = append(f.tasks, subject)
	return nil
}
func (f *fakeEffects) SendEmail(_ context.Context, _, to, _, _ string) error {
	f.emails = append(f.emails, to)
	return nil
}
func (f *fakeEffects) AddTagToContact(_ context.Context, _, _, tag string) error {
	f.tags = append(f.tags, tag)
	return nil
}
func (f *fakeEffects) AssignOwner(_ context.Context, _, _, _, email string) (string, error) {
	f.assign = append(f.assign, email)
	return "Manager", nil
}

func TestActionFactoryCreatesEachActionType(t *testing.T) {
	evt := event.Event{
		TenantID: "tenant_1", Type: event.LeadCreated,
		AggregateType: "lead", AggregateID: "lead_1",
		Payload: map[string]any{
			"email": "khach@example.vn", "full_name": "Khách A",
			"assigned_to": "user_sales", "contact_id": "ct_1",
		},
	}
	effects := &fakeEffects{}
	rules := []domain.Rule{
		{ActionType: "create_task", ActionConfig: map[string]any{"title": "Gọi điện"}},
		{ActionType: "send_email", ActionConfig: map[string]any{"subject": "Chào bạn"}},
		{ActionType: "add_tag", ActionConfig: map[string]any{"tag": "hot"}},
		{ActionType: "assign_owner", ActionConfig: map[string]any{"owner_email": "manager@forgecrm.vn"}},
	}
	for _, rule := range rules {
		action, err := NewAction(rule)
		if err != nil {
			t.Fatalf("factory %s: %v", rule.ActionType, err)
		}
		if _, err := action.Execute(context.Background(), evt, effects); err != nil {
			t.Fatalf("execute %s: %v", rule.ActionType, err)
		}
	}
	if len(effects.tasks) != 1 || len(effects.emails) != 1 ||
		len(effects.tags) != 1 || len(effects.assign) != 1 {
		t.Fatalf("unexpected effects: %+v", effects)
	}
	if _, err := NewAction(domain.Rule{ActionType: "add_tag"}); err == nil {
		t.Fatal("add_tag without config.tag must fail")
	}
}
