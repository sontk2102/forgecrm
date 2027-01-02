package domain

import "testing"

func candidates() []Candidate {
	return []Candidate{
		{UserID: "user_a", FullName: "A", Territory: "Hà Nội", OpenLeads: 5, TotalLeads: 10},
		{UserID: "user_b", FullName: "B", Territory: "TP.HCM", OpenLeads: 2, TotalLeads: 9},
		{UserID: "user_c", FullName: "C", Territory: "Hà Nội", OpenLeads: 1, TotalLeads: 4},
	}
}

func TestRoundRobinRotatesByTotalAssigned(t *testing.T) {
	// total = 23, 23 % 3 = 2 -> user_c in stable id order.
	picked, err := RoundRobinStrategy{}.Pick(Lead{}, candidates())
	if err != nil {
		t.Fatal(err)
	}
	if picked.UserID != "user_c" {
		t.Fatalf("expected user_c, got %s", picked.UserID)
	}
}

func TestLeastLoadedPicksFewestOpenLeads(t *testing.T) {
	picked, err := LeastLoadedStrategy{}.Pick(Lead{}, candidates())
	if err != nil {
		t.Fatal(err)
	}
	if picked.UserID != "user_c" {
		t.Fatalf("expected user_c, got %s", picked.UserID)
	}
}

func TestTerritoryPrefersMatchingTerritory(t *testing.T) {
	picked, err := TerritoryStrategy{}.Pick(Lead{Territory: "TP.HCM"}, candidates())
	if err != nil {
		t.Fatal(err)
	}
	if picked.UserID != "user_b" {
		t.Fatalf("expected user_b, got %s", picked.UserID)
	}
	// Unknown territory falls back to least loaded overall.
	picked, err = TerritoryStrategy{}.Pick(Lead{Territory: "Huế"}, candidates())
	if err != nil {
		t.Fatal(err)
	}
	if picked.UserID != "user_c" {
		t.Fatalf("expected fallback user_c, got %s", picked.UserID)
	}
}

func TestStrategyFactoryRejectsUnknown(t *testing.T) {
	if _, err := StrategyByName("random"); err == nil {
		t.Fatal("expected error for unknown strategy")
	}
	if _, err := (LeastLoadedStrategy{}).Pick(Lead{}, nil); err == nil {
		t.Fatal("expected error when no candidates")
	}
}
