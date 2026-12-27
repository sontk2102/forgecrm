package domain

import "strings"

// TerritoryStrategy prefers sales users covering the lead's territory
// (case-insensitive), then falls back to least-loaded within that pool.
type TerritoryStrategy struct{}

func (TerritoryStrategy) Name() string { return StrategyTerritory }

func (TerritoryStrategy) Pick(lead Lead, candidates []Candidate) (Candidate, error) {
	if err := requireCandidates(candidates); err != nil {
		return Candidate{}, err
	}
	var pool []Candidate
	for _, c := range candidates {
		if lead.Territory != "" && strings.EqualFold(c.Territory, lead.Territory) {
			pool = append(pool, c)
		}
	}
	if len(pool) == 0 {
		pool = candidates
	}
	return LeastLoadedStrategy{}.Pick(lead, pool)
}
