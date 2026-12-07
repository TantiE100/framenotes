package ratelimit

import (
	"fmt"
	"testing"
	"time"
)

type clock struct{ now time.Time }

func (c *clock) advance(d time.Duration) { c.now = c.now.Add(d) }

func newLimiter(limit int, window time.Duration) (*Limiter, *clock) {
	c := &clock{now: time.Date(2026, 11, 23, 6, 0, 0, 0, time.UTC)}
	limiter := New(limit, window)
	limiter.now = func() time.Time { return c.now }
	return limiter, c
}

func TestAllowLimitsPerKeyAndWindow(t *testing.T) {
	limiter, c := newLimiter(2, time.Minute)
	for i := 0; i < 2; i++ {
		if allowed, _ := limiter.Allow("a"); !allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	allowed, retryAfter := limiter.Allow("a")
	if allowed || retryAfter != time.Minute {
		t.Fatalf("third request should be blocked for a minute, got %v %v", allowed, retryAfter)
	}
	if allowed, _ := limiter.Allow("b"); !allowed {
		t.Fatal("another key has its own counter")
	}
	c.advance(time.Minute)
	if allowed, _ := limiter.Allow("a"); !allowed {
		t.Fatal("a new window should allow requests again")
	}
}

func TestRecordBlockedAndReset(t *testing.T) {
	limiter, c := newLimiter(3, 15*time.Minute)
	for i := 0; i < 3; i++ {
		limiter.Record("ana@example.com")
	}
	c.advance(5 * time.Minute)
	blocked, retryAfter := limiter.Blocked("ana@example.com")
	if !blocked || retryAfter != 10*time.Minute {
		t.Fatalf("expected blocked for 10 minutes, got %v %v", blocked, retryAfter)
	}
	limiter.Reset("ana@example.com")
	if blocked, _ := limiter.Blocked("ana@example.com"); blocked {
		t.Fatal("reset should clear the counter")
	}
}

func TestLockoutStartsWhenTheLimitIsReached(t *testing.T) {
	limiter := NewLockout(3, 15*time.Minute)
	c := &clock{now: time.Date(2026, 11, 23, 6, 0, 0, 0, time.UTC)}
	limiter.now = func() time.Time { return c.now }
	for i := 0; i < 3; i++ {
		if allowed, _ := limiter.Allow("ana"); !allowed {
			t.Fatalf("attempt %d is allowed", i+1)
		}
		c.advance(4 * time.Minute)
	}
	allowed, retryAfter := limiter.Allow("ana")
	if allowed || retryAfter != 11*time.Minute {
		t.Fatalf("the wait counts from the attempt that reached the limit (4 minutes ago), got %v %v", allowed, retryAfter)
	}
	c.advance(11 * time.Minute)
	if allowed, _ := limiter.Allow("ana"); !allowed {
		t.Fatal("after the wait the account can try again")
	}
}

func TestPlainLimiterKeepsItsFixedWindow(t *testing.T) {
	limiter, c := newLimiter(2, time.Minute)
	limiter.Allow("a")
	c.advance(30 * time.Second)
	limiter.Allow("a")
	if _, retryAfter := limiter.Allow("a"); retryAfter != 30*time.Second {
		t.Fatalf("a plain limiter counts from its first request, got %v", retryAfter)
	}
}

func TestEntriesDoNotGrowWithoutBound(t *testing.T) {
	limiter, c := newLimiter(5, 15*time.Minute)
	for minute := 0; minute < 24*60; minute++ {
		for client := 0; client < 20; client++ {
			limiter.Allow(fmt.Sprintf("login:%d:%d.0.113.%d", minute, client, client))
		}
		c.advance(time.Minute)
	}
	if size := len(limiter.counters); size > 20*(15+1+1) {
		t.Fatalf("a day of one-off keys must leave only the last window in memory, found %d entries", size)
	}
}

func TestSweepRemovesExpiredCounters(t *testing.T) {
	limiter, c := newLimiter(1, time.Minute)
	limiter.Allow("old")
	c.advance(2 * time.Minute)
	limiter.Allow("new")
	if _, found := limiter.counters["old"]; found {
		t.Fatal("expired counters should be swept")
	}
}
