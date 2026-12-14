package api

import (
	"context"
	"sync"
	"time"
)

// Limiter spaces requests out so the documented per-token read budget (60
// requests/minute) is never exceeded. A single limiter is shared by every
// request the CLI makes.
type Limiter struct {
	mu       sync.Mutex
	interval time.Duration
	next     time.Time
	now      func() time.Time
	sleep    func(context.Context, time.Duration) error
}

// NewLimiter builds a limiter for perMinute requests per minute. A value <= 0
// disables throttling.
func NewLimiter(perMinute int) *Limiter {
	l := &Limiter{now: time.Now, sleep: SleepContext}
	if perMinute > 0 {
		l.interval = time.Minute / time.Duration(perMinute)
	}
	return l
}

// Wait blocks until the next slot is available or the context is cancelled.
func (l *Limiter) Wait(ctx context.Context) error {
	if l == nil {
		return ctx.Err()
	}
	l.mu.Lock()
	interval := l.interval
	if interval <= 0 {
		l.mu.Unlock()
		return ctx.Err()
	}
	now := l.now()
	if l.next.IsZero() || l.next.Before(now) {
		l.next = now
	}
	wait := l.next.Sub(now)
	l.next = l.next.Add(interval)
	l.mu.Unlock()
	if wait <= 0 {
		return ctx.Err()
	}
	return l.sleep(ctx, wait)
}

// Pause postpones the next request by d, used after a documented 429.
func (l *Limiter) Pause(d time.Duration) {
	if l == nil || d <= 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	until := l.now().Add(d)
	if until.After(l.next) {
		l.next = until
	}
}

// SleepContext sleeps for d or returns early when the context is cancelled.
func SleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// Jitter returns an exponentially growing, slightly randomized backoff delay.
func Jitter(base time.Duration, attempt int, max time.Duration) time.Duration {
	if base <= 0 {
		base = 500 * time.Millisecond
	}
	d := base
	for i := 1; i < attempt && d < max; i++ {
		d *= 2
	}
	if max > 0 && d > max {
		d = max
	}
	return d
}
