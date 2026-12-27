// Package audit defines the audit-log port. Every mutating use case records
// who did what to which record, inside the same transaction.
package audit

import "context"

type Entry struct {
	TenantID   string
	ActorID    string
	Action     string
	EntityType string
	EntityID   string
	Detail     string
}

type Writer interface {
	Record(ctx context.Context, entry Entry) error
}
