package intake

import "context"

// ScoreStep derives a simple lead score from source and data completeness
// when the caller did not supply one.
type ScoreStep struct{}

func (ScoreStep) Name() string { return "score" }

func (ScoreStep) Process(_ context.Context, intake *Context) error {
	lead := &intake.Lead
	if lead.Score > 0 {
		return nil
	}
	score := 10
	switch lead.Source {
	case "referral":
		score += 40
	case "website":
		score += 25
	case "event":
		score += 20
	case "cold_call":
		score += 5
	}
	if lead.Email != "" {
		score += 15
	}
	if lead.Phone != "" {
		score += 15
	}
	if lead.CompanyName != "" {
		score += 15
	}
	if score > 100 {
		score = 100
	}
	lead.Score = score
	return nil
}
