package linter

import (
	"maps"
	"sync"
	"time"
)

// Timing adds up the time that linters work, over all files. A nil Timing measures nothing.
type Timing struct {
	mu     sync.Mutex
	byName map[string]time.Duration
}

// Add adds d to the time of a linter.
func (t *Timing) Add(name string, d time.Duration) {
	if t == nil {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	if t.byName == nil {
		t.byName = map[string]time.Duration{}
	}

	t.byName[name] += d
}

// Since adds the time from start until now: "defer t.Since(name, time.Now())".
func (t *Timing) Since(name string, start time.Time) { t.Add(name, time.Since(start)) }

// All returns the times by name.
func (t *Timing) All() map[string]time.Duration {
	if t == nil {
		return nil
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	return maps.Clone(t.byName)
}
