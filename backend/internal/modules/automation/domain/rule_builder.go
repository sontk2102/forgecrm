package domain

// RuleBuilder is the Builder pattern for automation rules: it assembles a
// rule step by step and validates the whole at Build time, so an invalid
// combination can never reach persistence.
type RuleBuilder struct {
	rule Rule
}

func NewRuleBuilder(tenantID, name string) *RuleBuilder {
	return &RuleBuilder{rule: Rule{TenantID: tenantID, Name: name, Enabled: true}}
}

func (b *RuleBuilder) On(trigger string) *RuleBuilder {
	b.rule.Trigger = trigger
	return b
}

func (b *RuleBuilder) When(field, operator, value string) *RuleBuilder {
	b.rule.ConditionField = field
	b.rule.ConditionOperator = operator
	b.rule.ConditionValue = value
	return b
}

func (b *RuleBuilder) Then(actionType string, config map[string]any) *RuleBuilder {
	b.rule.ActionType = actionType
	b.rule.ActionConfig = config
	return b
}

func (b *RuleBuilder) Enabled(enabled bool) *RuleBuilder {
	b.rule.Enabled = enabled
	return b
}

func (b *RuleBuilder) WithID(id string) *RuleBuilder {
	b.rule.ID = id
	return b
}

func (b *RuleBuilder) Build() (Rule, error) {
	rule := b.rule
	rule.Normalize()
	if err := rule.Validate(); err != nil {
		return Rule{}, err
	}
	return rule, nil
}
