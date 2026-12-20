package ratelimit

import (
	"sync"
	"time"
)

const defaultMaxKeys = 10000

type entry struct {
	times    []time.Time
	lastSeen time.Time
}

// Limiter là bộ giới hạn tần suất cửa sổ trượt trong bộ nhớ, an toàn đồng thời,
// có giới hạn số khóa để không phình bộ nhớ vô hạn.
type Limiter struct {
	limit     int
	window    time.Duration
	maxKeys   int
	now       func() time.Time
	mu        sync.Mutex
	entries   map[string]*entry
	lastPrune time.Time
}

type Option func(*Limiter)

func WithClock(now func() time.Time) Option {
	return func(l *Limiter) {
		if now != nil {
			l.now = now
		}
	}
}

func WithMaxKeys(max int) Option {
	return func(l *Limiter) {
		if max > 0 {
			l.maxKeys = max
		}
	}
}

func New(limit int, window time.Duration, opts ...Option) *Limiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	l := &Limiter{
		limit:   limit,
		window:  window,
		maxKeys: defaultMaxKeys,
		now:     time.Now,
		entries: make(map[string]*entry),
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// Allow kiểm tra một request theo key; nếu bị chặn, retryAfter là thời gian tới khi
// một lượt cũ hết hạn khỏi cửa sổ trượt.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)

	if len(l.entries) > 0 && now.Sub(l.lastPrune) >= l.window {
		l.pruneAllLocked(cutoff)
		l.lastPrune = now
	}

	e, exists := l.entries[key]
	if !exists {
		if l.maxKeys > 0 && len(l.entries) >= l.maxKeys {
			l.pruneAllLocked(cutoff)
			for len(l.entries) >= l.maxKeys {
				l.evictOldestLocked()
			}
		}
		e = &entry{}
		l.entries[key] = e
	}

	// Bỏ các mốc thời gian đã trượt khỏi cửa sổ.
	kept := e.times[:0]
	for _, ts := range e.times {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	e.times = kept
	e.lastSeen = now

	if len(e.times) >= l.limit {
		retry := e.times[0].Add(l.window).Sub(now)
		if retry < 0 {
			retry = 0
		}
		return false, retry
	}
	e.times = append(e.times, now)
	return true, 0
}

func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func (l *Limiter) Size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

func (l *Limiter) pruneAllLocked(cutoff time.Time) {
	for k, e := range l.entries {
		kept := e.times[:0]
		for _, ts := range e.times {
			if ts.After(cutoff) {
				kept = append(kept, ts)
			}
		}
		e.times = kept
		if len(e.times) == 0 {
			delete(l.entries, k)
		}
	}
}

func (l *Limiter) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	first := true
	for k, e := range l.entries {
		if first || e.lastSeen.Before(oldest) {
			oldestKey = k
			oldest = e.lastSeen
			first = false
		}
	}
	if !first {
		delete(l.entries, oldestKey)
	}
}
