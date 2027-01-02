package domain

import "sort"

// RoundRobinStrategy rotates through sales users in a stable order. The
// rotation offset derives from total assigned leads, so it survives restarts
// without a separate counter table.
type RoundRobinStrategy struct{}

func (RoundRobinStrategy) Name() string { return StrategyRoundRobin }

func (RoundRobinStrategy) Pick(_ Lead, candidates []Candidate) (Candidate, error) {
	if err := requireCandidates(candidates); err != nil {
		return Candidate{}, err
	}
	sorted := append([]Candidate{}, candidates...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].UserID < sorted[j].UserID })
	total := 0
	for _, c := range sorted {
		total += c.TotalLeads
	}
	return sorted[total%len(sorted)], nil
}
