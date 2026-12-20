package ratelimit_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"sutraapp/server/internal/ratelimit"
)

func TestLimiterSlidingWindowAndRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	l := ratelimit.New(2, time.Minute, ratelimit.WithClock(clock))

	ok, retry := l.Allow("ip:1.2.3.4")
	if !ok || retry != 0 {
		t.Fatalf("request 1: ok=%v retry=%v", ok, retry)
	}
	now = now.Add(10 * time.Second)
	ok, retry = l.Allow("ip:1.2.3.4")
	if !ok || retry != 0 {
		t.Fatalf("request 2: ok=%v retry=%v", ok, retry)
	}
	now = now.Add(10 * time.Second)
	ok, retry = l.Allow("ip:1.2.3.4")
	if ok {
		t.Fatal("request 3 phải bị giới hạn")
	}
	if retry != 40*time.Second {
		t.Fatalf("retryAfter = %v, muốn 40s", retry)
	}

	// Sau khi request đầu hết hạn cửa sổ, được phép lại; retryAfter tính từ request thứ hai.
	now = now.Add(40 * time.Second) // t0+60s
	ok, retry = l.Allow("ip:1.2.3.4")
	if !ok || retry != 0 {
		t.Fatalf("sau khi trượt cửa sổ phải cho phép: ok=%v retry=%v", ok, retry)
	}
	ok, retry = l.Allow("ip:1.2.3.4")
	if ok {
		t.Fatal("request kế tiếp phải bị chặn")
	}
	if retry != 10*time.Second {
		t.Fatalf("retryAfter = %v, muốn 10s (request 2 tại t0+10s)", retry)
	}
}

func TestLimiterKeysIndependentAndReset(t *testing.T) {
	now := time.Now()
	l := ratelimit.New(1, time.Minute, ratelimit.WithClock(func() time.Time { return now }))

	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("a lần 1 phải được phép")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("a lần 2 phải bị chặn")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("b phải độc lập với a")
	}
	l.Reset("a")
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("sau Reset a phải được phép")
	}
}

func TestLimiterBoundedCleanup(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	l := ratelimit.New(1, time.Minute, ratelimit.WithClock(func() time.Time { return now }), ratelimit.WithMaxKeys(2))

	l.Allow("a")
	now = now.Add(time.Second)
	l.Allow("b")
	now = now.Add(time.Second)
	l.Allow("c") // phải evict khóa cũ để map <= 2
	if got := l.Size(); got > 2 {
		t.Fatalf("Size = %d, muốn <= 2", got)
	}

	// Sau khi mọi khóa hết hạn, cleanup dọn sạch và không giữ khóa rác.
	now = now.Add(2 * time.Minute)
	l.Allow("d")
	if got := l.Size(); got > 2 {
		t.Fatalf("Size sau cleanup = %d, muốn <= 2", got)
	}
	if ok, _ := l.Allow("d"); ok {
		t.Fatal("d phải bị chặn ở lần 2 (limit 1)")
	}
}

func TestLimiterConcurrentAllow(t *testing.T) {
	l := ratelimit.New(10, time.Minute)
	var allowed int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := l.Allow("same-key"); ok {
				atomic.AddInt64(&allowed, 1)
			}
		}()
	}
	wg.Wait()
	if allowed != 10 {
		t.Fatalf("số lần được phép = %d, muốn đúng 10", allowed)
	}
}
