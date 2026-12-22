package api

import (
	"strconv"
	"sync"
	"time"
)

// limiter counts requests per address in fixed windows (for example one
// minute). It is simple and good enough for one server; several servers behind
// a load balancer would need a shared counter, such as one in the database.
type limiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	now     func() time.Time
	windows map[string]*window
}

type window struct {
	start time.Time
	count int
}

func newLimiter(max int, per time.Duration, now func() time.Time) *limiter {
	return &limiter{max: max, window: per, now: now, windows: map[string]*window{}}
}

// allow counts one request from key. When the limit is reached it returns
// false and the number of seconds until the window ends, for Retry-After.
func (l *limiter) allow(key string) (bool, string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	// Forget finished windows now and then, so the map does not grow forever.
	if len(l.windows) > 10_000 {
		for k, w := range l.windows {
			if now.Sub(w.start) >= l.window {
				delete(l.windows, k)
			}
		}
	}

	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) >= l.window {
		l.windows[key] = &window{start: now, count: 1}
		return true, ""
	}
	if w.count >= l.max {
		wait := l.window - now.Sub(w.start)
		return false, strconv.Itoa(int(wait.Seconds()) + 1)
	}
	w.count++
	return true, ""
}
