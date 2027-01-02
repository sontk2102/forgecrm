// Package application holds the CQRS-lite handler contracts shared by all
// modules: commands mutate, queries read, both are plain structs handled by
// a dedicated handler type.
package application

import "context"

// CommandHandler executes one command type and returns a result.
type CommandHandler[C any, R any] interface {
	Handle(ctx context.Context, cmd C) (R, error)
}

// QueryHandler executes one query type.
type QueryHandler[Q any, R any] interface {
	Handle(ctx context.Context, query Q) (R, error)
}

// HandlerFunc adapts a function to CommandHandler.
type HandlerFunc[C any, R any] func(ctx context.Context, cmd C) (R, error)

func (f HandlerFunc[C, R]) Handle(ctx context.Context, cmd C) (R, error) {
	return f(ctx, cmd)
}
