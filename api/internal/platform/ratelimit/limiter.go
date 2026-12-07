package ratelimit

import (
	"sync"
	"time"
)

const sweepEvery = time.Minute

type Limiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	counters  map[string]*counter
	lastSweep time.Time
	lockout   bool
	now       func() time.Time
}

type counter struct {
	start time.Time
	count int
}

func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, counters: map[string]*counter{}, now: time.Now}
}

func NewLockout(limit int, window time.Duration) *Limiter {
	limiter := New(limit, window)
	limiter.lockout = true
	return limiter
}

func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	current := l.current(key)
	if current.count >= l.limit {
		return false, l.retryAfter(current)
	}
	current.count++
	if l.lockout && current.count >= l.limit {
		current.start = l.now()
	}
	return true, 0
}

func (l *Limiter) Blocked(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	current := l.current(key)
	if current.count >= l.limit {
		return true, l.retryAfter(current)
	}
	return false, 0
}

func (l *Limiter) Record(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.current(key).count++
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.counters, key)
}

func (l *Limiter) current(key string) *counter {
	now := l.now()
	if now.Sub(l.lastSweep) >= sweepEvery {
		for k, c := range l.counters {
			if now.Sub(c.start) >= l.window {
				delete(l.counters, k)
			}
		}
		l.lastSweep = now
	}
	current, found := l.counters[key]
	if !found || now.Sub(current.start) >= l.window {
		current = &counter{start: now}
		l.counters[key] = current
	}
	return current
}

func (l *Limiter) retryAfter(current *counter) time.Duration {
	return current.start.Add(l.window).Sub(l.now())
}
