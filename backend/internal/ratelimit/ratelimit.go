package ratelimit

import (
	"sync"
	"time"
)

// Limiter is a fixed-window in-memory limiter. It is intentionally
// per-process because iQuery runs as a single instance with SQLite.
type Limiter struct {
	mu      sync.Mutex
	entries map[string]entry
}

type entry struct {
	windowStart time.Time
	count       int
}

func New() *Limiter {
	return &Limiter{entries: make(map[string]entry)}
}

func (l *Limiter) Allow(key string, limit int, window time.Duration, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[key]
	if !ok || !now.Before(e.windowStart.Add(window)) {
		l.entries[key] = entry{windowStart: now, count: 1}
		if len(l.entries) > 5000 {
			l.pruneLocked(now, window)
		}
		return true
	}
	if e.count >= limit {
		return false
	}
	e.count++
	l.entries[key] = e
	return true
}

func (l *Limiter) pruneLocked(now time.Time, window time.Duration) {
	for key, e := range l.entries {
		if !now.Before(e.windowStart.Add(window)) {
			delete(l.entries, key)
		}
	}
}
