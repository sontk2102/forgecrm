package intake

import (
	"context"
	"testing"

	"forgecrm/internal/modules/sales/domain"
	"forgecrm/internal/shared/kernel"
)

type fakeChecker struct{ duplicate bool }

func (f fakeChecker) FindDuplicateLead(_ context.Context, _, _, _ string) (domain.Lead, bool, error) {
	return domain.Lead{FirstName: "Đã", LastName: "Có"}, f.duplicate, nil
}
func (f fakeChecker) FindDuplicateContact(_ context.Context, _, _, _ string) (bool, error) {
	return false, nil
}

type fakeCandidates struct{}

func (fakeCandidates) Candidates(_ context.Context, _ string) ([]domain.Candidate, error) {
	return []domain.Candidate{
		{UserID: "user_a", Territory: "Hà Nội", OpenLeads: 3},
		{UserID: "user_b", Territory: "TP.HCM", OpenLeads: 0},
	}, nil
}
func (fakeCandidates) TenantStrategy(_ context.Context, _ string) (string, error) {
	return domain.StrategyTerritory, nil
}

func TestIntakeChainAssignsByTerritoryAndScores(t *testing.T) {
	pipeline := NewPipeline(
		NormalizeStep{}, ValidateStep{},
		DedupeStep{Checker: fakeChecker{}},
		AssignStep{Source: fakeCandidates{}},
		ScoreStep{},
	)
	intake := &Context{
		Actor: kernel.Actor{UserID: "user_admin", TenantID: "tenant_1", Role: kernel.RoleAdmin},
		Lead: domain.Lead{
			TenantID: "tenant_1", FirstName: "Khách", Email: "KHACH@Example.VN",
			Phone: "+84 901 234 567", Source: "referral", Territory: "TP.HCM",
			CompanyName: "Công ty X",
		},
	}
	if err := pipeline.Run(context.Background(), intake); err != nil {
		t.Fatal(err)
	}
	if intake.Lead.AssignedTo != "user_b" {
		t.Fatalf("expected territory assignment to user_b, got %s", intake.Lead.AssignedTo)
	}
	if intake.Lead.Email != "khach@example.vn" || intake.Lead.Phone != "0901234567" {
		t.Fatalf("normalize failed: %s %s", intake.Lead.Email, intake.Lead.Phone)
	}
	if intake.Lead.Score < 80 {
		t.Fatalf("referral lead with full data should score high, got %d", intake.Lead.Score)
	}
}

func TestIntakeChainRejectsDuplicate(t *testing.T) {
	pipeline := NewPipeline(
		NormalizeStep{}, ValidateStep{},
		DedupeStep{Checker: fakeChecker{duplicate: true}},
	)
	intake := &Context{Lead: domain.Lead{
		TenantID: "tenant_1", FirstName: "Trùng", Email: "trung@example.vn",
	}}
	if err := pipeline.Run(context.Background(), intake); err == nil {
		t.Fatal("duplicate lead must be rejected")
	}
}
