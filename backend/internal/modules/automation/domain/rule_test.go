package domain

import "testing"

func TestRuleBuilderValidates(t *testing.T) {
	rule, err := NewRuleBuilder("tenant_1", "Lead nóng").
		On("lead_created").When("score", "gte", "80").
		Then("assign_owner", map[string]any{"owner_email": "manager@forgecrm.vn"}).
		Build()
	if err != nil {
		t.Fatal(err)
	}
	if !rule.Matches(map[string]any{"score": float64(85)}) {
		t.Fatal("score 85 must match gte 80")
	}
	if rule.Matches(map[string]any{"score": float64(50)}) {
		t.Fatal("score 50 must not match gte 80")
	}
	if _, err := NewRuleBuilder("tenant_1", "Sai trigger").
		On("unknown_trigger").Then("create_task", nil).Build(); err == nil {
		t.Fatal("invalid trigger must fail build")
	}
}

func TestRuleConditionOperators(t *testing.T) {
	eq := Rule{ConditionField: "source", ConditionOperator: "eq", ConditionValue: "website"}
	if !eq.Matches(map[string]any{"source": "Website"}) {
		t.Fatal("eq must be case-insensitive")
	}
	contains := Rule{ConditionField: "title", ConditionOperator: "contains", ConditionValue: "crm"}
	if !contains.Matches(map[string]any{"title": "Triển khai CRM lớn"}) {
		t.Fatal("contains must match substring")
	}
	always := Rule{}
	if !always.Matches(map[string]any{}) {
		t.Fatal("empty condition always matches")
	}
}
