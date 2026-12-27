package domain

import (
	"testing"
	"time"
)

func TestLeadStateMachine(t *testing.T) {
	lead := Lead{Status: LeadNew}
	if err := lead.TransitionTo(LeadWorking); err != nil {
		t.Fatal(err)
	}
	if err := lead.TransitionTo(LeadQualified); err != nil {
		t.Fatal(err)
	}
	// Converted only through convert use case.
	if err := lead.TransitionTo(LeadConverted); err == nil {
		t.Fatal("expected direct convert transition to be rejected")
	}
	converted := Lead{Status: LeadConverted}
	if err := converted.TransitionTo(LeadWorking); err == nil {
		t.Fatal("converted must be terminal")
	}
}

func TestDealStateMachineRejectsSkippingStages(t *testing.T) {
	deal := Deal{Stage: StageNew, Probability: 10}
	if err := deal.TransitionTo(StageNegotiation, "", time.Now()); err == nil {
		t.Fatal("new -> negotiation must be rejected")
	}
	if err := deal.TransitionTo(StageWon, "", time.Now()); err == nil {
		t.Fatal("new -> won must be rejected")
	}
	steps := []DealStage{StageQualified, StageProposal, StageNegotiation, StageWon}
	for _, stage := range steps {
		if err := deal.TransitionTo(stage, "", time.Now()); err != nil {
			t.Fatalf("transition to %s failed: %v", stage, err)
		}
	}
	if deal.Probability != 100 || deal.ClosedAt == nil {
		t.Fatal("won deal must have probability 100 and closed_at")
	}
	// Reopen goes back to negotiation.
	if err := deal.TransitionTo(StageNegotiation, "", time.Now()); err != nil {
		t.Fatal(err)
	}
	if deal.ClosedAt != nil {
		t.Fatal("reopened deal must clear closed_at")
	}
	if err := deal.TransitionTo(StageLost, "giá cao", time.Now()); err != nil {
		t.Fatal(err)
	}
	if deal.LostReason != "giá cao" || deal.Probability != 0 {
		t.Fatal("lost deal must keep reason and probability 0")
	}
}
