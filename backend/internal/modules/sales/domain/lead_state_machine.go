package domain

import "forgecrm/internal/shared/apperr"

// LeadStateMachine encodes the lead lifecycle (State pattern). Converted is
// terminal and reachable only through the convert use case, never by a raw
// status change.
var leadTransitions = map[LeadStatus][]LeadStatus{
	LeadNew:         {LeadWorking, LeadQualified, LeadUnqualified},
	LeadWorking:     {LeadQualified, LeadUnqualified},
	LeadQualified:   {LeadWorking, LeadUnqualified},
	LeadUnqualified: {LeadWorking},
	LeadConverted:   {},
}

func CanTransitionLead(from, to LeadStatus) bool {
	for _, allowed := range leadTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

func (l *Lead) TransitionTo(to LeadStatus) error {
	if to == LeadConverted {
		return apperr.Validation("dùng chức năng chuyển đổi lead thay vì đổi trạng thái trực tiếp")
	}
	if !CanTransitionLead(l.Status, to) {
		return apperr.Conflict("không thể chuyển lead từ " + string(l.Status) + " sang " + string(to))
	}
	l.Status = to
	return nil
}
