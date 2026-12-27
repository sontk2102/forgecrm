package observability

import (
	"sort"
	"sync"
	"time"
)

// MemoryMetrics is a tiny thread-safe metrics sink. It proves the decorator
// seam; production would export the same observations to Prometheus.
type MemoryMetrics struct {
	mu       sync.Mutex
	commands map[string]*commandStats
}

type commandStats struct {
	Count    int
	Failures int
	TotalMs  int64
}

func NewMemoryMetrics() *MemoryMetrics {
	return &MemoryMetrics{commands: map[string]*commandStats{}}
}

func (m *MemoryMetrics) ObserveCommand(name string, duration time.Duration, failed bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	stats, ok := m.commands[name]
	if !ok {
		stats = &commandStats{}
		m.commands[name] = stats
	}
	stats.Count++
	stats.TotalMs += duration.Milliseconds()
	if failed {
		stats.Failures++
	}
}

// Snapshot returns a stable copy for diagnostics and tests.
func (m *MemoryMetrics) Snapshot() map[string]commandStats {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]commandStats, len(m.commands))
	names := make([]string, 0, len(m.commands))
	for name := range m.commands {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		out[name] = *m.commands[name]
	}
	return out
}
