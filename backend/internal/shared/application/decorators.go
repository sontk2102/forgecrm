package application

import (
	"context"
	"log/slog"
	"time"
)

// MetricsSink is the minimal metrics port the decorator needs; the platform
// layer supplies an in-memory implementation that can later be swapped for
// Prometheus without touching use cases.
type MetricsSink interface {
	ObserveCommand(name string, duration time.Duration, failed bool)
}

// LoggingDecorator wraps a command handler with structured logging
// (Decorator pattern): cross-cutting concerns stay out of business logic.
type LoggingDecorator[C any, R any] struct {
	Name  string
	Inner CommandHandler[C, R]
	Log   *slog.Logger
}

func (d LoggingDecorator[C, R]) Handle(ctx context.Context, cmd C) (R, error) {
	start := time.Now()
	result, err := d.Inner.Handle(ctx, cmd)
	d.Log.InfoContext(ctx, "command handled",
		"command", d.Name,
		"duration_ms", time.Since(start).Milliseconds(),
		"failed", err != nil)
	return result, err
}

// MetricsDecorator records duration and failure for every command.
type MetricsDecorator[C any, R any] struct {
	Name    string
	Inner   CommandHandler[C, R]
	Metrics MetricsSink
}

func (d MetricsDecorator[C, R]) Handle(ctx context.Context, cmd C) (R, error) {
	start := time.Now()
	result, err := d.Inner.Handle(ctx, cmd)
	d.Metrics.ObserveCommand(d.Name, time.Since(start), err != nil)
	return result, err
}
