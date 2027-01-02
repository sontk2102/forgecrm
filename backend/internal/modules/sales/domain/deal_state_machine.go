package domain

import (
	"time"

	"forgecrm/internal/shared/apperr"
)

// Deal pipeline state machine: forward progress, one step back for
// corrections, won/lost from any open stage, reopening a closed deal goes
// back to negotiation. Skipping stages (new -> negotiation) is rejected so
// funnel reporting stays meaningful.
var dealTransitions = map[DealStage][]DealStage{
	StageNew:         {StageQualified, StageLost},
	StageQualified:   {StageNew, StageProposal, StageLost},
	StageProposal:    {StageQualified, StageNegotiation, StageLost},
	StageNegotiation: {StageProposal, StageWon, StageLost},
	StageWon:         {StageNegotiation},
	StageLost:        {StageNegotiation},
}

func CanTransitionDeal(from, to DealStage) bool {
	for _, allowed := range dealTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// TransitionTo moves the deal and maintains probability/closed metadata.
func (d *Deal) TransitionTo(to DealStage, lostReason string, now time.Time) error {
	if !to.Valid() {
		return apperr.Validation("giai đoạn deal không hợp lệ")
	}
	if d.Stage == to {
		return nil
	}
	if !CanTransitionDeal(d.Stage, to) {
		return apperr.Conflict("không thể chuyển deal từ " + string(d.Stage) + " sang " + string(to) + " (không bỏ qua giai đoạn)")
	}
	d.Stage = to
	d.Probability = StageProbability[to]
	if to.IsClosed() {
		closed := now
		d.ClosedAt = &closed
		if to == StageLost {
			d.LostReason = lostReason
		}
	} else {
		d.ClosedAt = nil
		d.LostReason = ""
	}
	return nil
}
