package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// Matches evaluates the rule condition against an event payload. An empty
// condition field means "always run".
func (r Rule) Matches(payload map[string]any) bool {
	if r.ConditionField == "" {
		return true
	}
	raw, ok := payload[r.ConditionField]
	if !ok {
		return false
	}
	actual := fmt.Sprint(raw)
	switch r.ConditionOperator {
	case "contains":
		return strings.Contains(strings.ToLower(actual), strings.ToLower(r.ConditionValue))
	case "gte":
		actualNum, err1 := strconv.ParseFloat(actual, 64)
		expectedNum, err2 := strconv.ParseFloat(r.ConditionValue, 64)
		return err1 == nil && err2 == nil && actualNum >= expectedNum
	default: // eq
		return strings.EqualFold(actual, r.ConditionValue)
	}
}
