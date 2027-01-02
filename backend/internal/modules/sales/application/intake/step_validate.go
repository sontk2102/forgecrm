package intake

import "context"

// ValidateStep enforces lead invariants.
type ValidateStep struct{}

func (ValidateStep) Name() string { return "validate" }

func (ValidateStep) Process(_ context.Context, intake *Context) error {
	return intake.Lead.Validate()
}
