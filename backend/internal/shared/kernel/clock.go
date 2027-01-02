package kernel

import "time"

// Clock is a port so SLA and scheduling logic can be tested with a fixed
// time instead of the wall clock.
type Clock interface {
	Now() time.Time
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }

// FixedClock is used by tests.
type FixedClock struct{ Instant time.Time }

func (c FixedClock) Now() time.Time { return c.Instant }
