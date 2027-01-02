package domain

import (
	"time"

	"forgecrm/internal/shared/apperr"
)

// Ticket lifecycle state machine: resolved tickets can reopen to open,
// closed is terminal.
var ticketTransitions = map[Status][]Status{
	StatusNew:      {StatusOpen, StatusPending, StatusResolved},
	StatusOpen:     {StatusPending, StatusResolved},
	StatusPending:  {StatusOpen, StatusResolved},
	StatusResolved: {StatusOpen, StatusClosed},
	StatusClosed:   {},
}

func CanTransitionTicket(from, to Status) bool {
	for _, allowed := range ticketTransitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

func (t *Ticket) TransitionTo(to Status, now time.Time) error {
	if t.Status == to {
		return nil
	}
	if !CanTransitionTicket(t.Status, to) {
		return apperr.Conflict("không thể chuyển ticket từ " + string(t.Status) + " sang " + string(to))
	}
	t.Status = to
	if to == StatusResolved {
		resolved := now
		t.ResolvedAt = &resolved
	}
	if to == StatusOpen {
		t.ResolvedAt = nil
	}
	return nil
}
