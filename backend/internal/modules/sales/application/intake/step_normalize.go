package intake

import "context"

// NormalizeStep canonicalizes input before validation and dedupe so
// "0901 234 567" and "+84901234567" are the same lead.
type NormalizeStep struct{}

func (NormalizeStep) Name() string { return "normalize" }

func (NormalizeStep) Process(_ context.Context, intake *Context) error {
	intake.Lead.Normalize()
	return nil
}
