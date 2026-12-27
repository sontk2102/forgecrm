package domain

import "forgecrm/internal/shared/apperr"

// Candidate is a sales user eligible for lead assignment, with current load.
type Candidate struct {
	UserID     string
	FullName   string
	Territory  string
	OpenLeads  int
	TotalLeads int
}

// AssignmentStrategy is the Strategy pattern: the tenant picks how new leads
// are distributed without the intake pipeline changing.
type AssignmentStrategy interface {
	Name() string
	Pick(lead Lead, candidates []Candidate) (Candidate, error)
}

const (
	StrategyRoundRobin  = "round_robin"
	StrategyLeastLoaded = "least_loaded"
	StrategyTerritory   = "territory"
)

// StrategyByName is a small factory for strategies.
func StrategyByName(name string) (AssignmentStrategy, error) {
	switch name {
	case StrategyRoundRobin, "":
		return RoundRobinStrategy{}, nil
	case StrategyLeastLoaded:
		return LeastLoadedStrategy{}, nil
	case StrategyTerritory:
		return TerritoryStrategy{}, nil
	default:
		return nil, apperr.Validation("chiến lược chia lead không hợp lệ: " + name)
	}
}

func requireCandidates(candidates []Candidate) error {
	if len(candidates) == 0 {
		return apperr.Conflict("tenant chưa có nhân viên sales để chia lead")
	}
	return nil
}
