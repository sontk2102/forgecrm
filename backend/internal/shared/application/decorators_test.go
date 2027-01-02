package application

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

type fakeMetrics struct {
	calls  int
	failed int
}

func (m *fakeMetrics) ObserveCommand(_ string, _ time.Duration, failed bool) {
	m.calls++
	if failed {
		m.failed++
	}
}

func TestDecoratorsWrapHandler(t *testing.T) {
	metrics := &fakeMetrics{}
	inner := HandlerFunc[string, string](func(_ context.Context, cmd string) (string, error) {
		if cmd == "fail" {
			return "", errors.New("boom")
		}
		return "ok:" + cmd, nil
	})
	decorated := LoggingDecorator[string, string]{
		Name: "test.command", Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Inner: MetricsDecorator[string, string]{
			Name: "test.command", Metrics: metrics, Inner: inner,
		},
	}
	result, err := decorated.Handle(context.Background(), "ping")
	if err != nil || result != "ok:ping" {
		t.Fatalf("unexpected result %q err %v", result, err)
	}
	if _, err := decorated.Handle(context.Background(), "fail"); err == nil {
		t.Fatal("expected error")
	}
	if metrics.calls != 2 || metrics.failed != 1 {
		t.Fatalf("metrics calls=%d failed=%d", metrics.calls, metrics.failed)
	}
}
