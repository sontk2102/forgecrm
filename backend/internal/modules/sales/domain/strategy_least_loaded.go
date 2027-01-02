package domain

import "sort"

// LeastLoadedStrategy assigns to the sales user with fewest open leads,
// breaking ties by total leads then id for determinism.
type LeastLoadedStrategy struct{}

func (LeastLoadedStrategy) Name() string { return StrategyLeastLoaded }

func (LeastLoadedStrategy) Pick(_ Lead, candidates []Candidate) (Candidate, error) {
	if err := requireCandidates(candidates); err != nil {
		return Candidate{}, err
	}
	sorted := append([]Candidate{}, candidates...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].OpenLeads != sorted[j].OpenLeads {
			return sorted[i].OpenLeads < sorted[j].OpenLeads
		}
		if sorted[i].TotalLeads != sorted[j].TotalLeads {
			return sorted[i].TotalLeads < sorted[j].TotalLeads
		}
		return sorted[i].UserID < sorted[j].UserID
	})
	return sorted[0], nil
}
