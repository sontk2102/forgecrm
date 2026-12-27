package domain

import (
	"testing"
	"time"
)

func TestTicketStateMachineAndSLA(t *testing.T) {
	now := time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC)
	ticket := Ticket{Subject: "Lỗi đồng bộ", Priority: "urgent", Status: StatusNew}
	ticket.Normalize(now)
	if ticket.SLADueAt == nil || !ticket.SLADueAt.Equal(now.Add(4*time.Hour)) {
		t.Fatalf("urgent SLA must be 4h, got %v", ticket.SLADueAt)
	}
	if ticket.Overdue(now.Add(5*time.Hour)) != true {
		t.Fatal("open ticket past SLA must be overdue")
	}
	if err := ticket.TransitionTo(StatusClosed, now); err == nil {
		t.Fatal("new -> closed must be rejected")
	}
	if err := ticket.TransitionTo(StatusOpen, now); err != nil {
		t.Fatal(err)
	}
	if err := ticket.TransitionTo(StatusResolved, now); err != nil {
		t.Fatal(err)
	}
	if ticket.Overdue(now.Add(100 * time.Hour)) {
		t.Fatal("resolved ticket is never overdue")
	}
	if err := ticket.TransitionTo(StatusClosed, now); err != nil {
		t.Fatal(err)
	}
	if err := ticket.TransitionTo(StatusOpen, now); err == nil {
		t.Fatal("closed must be terminal")
	}
}
