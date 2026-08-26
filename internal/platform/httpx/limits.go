package httpx

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type TokenBucket struct {
	mu       sync.Mutex
	capacity int
	tokens   int
	refill   time.Duration
	last     time.Time
}

func NewTokenBucket(capacity int, refill time.Duration) *TokenBucket {
	if capacity < 1 {
		capacity = 1
	}
	if refill <= 0 {
		refill = time.Second
	}
	return &TokenBucket{capacity: capacity, tokens: capacity, refill: refill, last: time.Now()}
}
func (b *TokenBucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(b.last)
	if elapsed >= b.refill {
		add := int(elapsed / b.refill)
		b.tokens += add
		if b.tokens > b.capacity {
			b.tokens = b.capacity
		}
		b.last = now
	}
	if b.tokens == 0 {
		return false
	}
	b.tokens--
	return true
}
func Limit(next http.Handler, b *TokenBucket) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !b.Allow() {
			w.Header().Set("Retry-After", "1")
			Error(w, r, 429, fmt.Errorf("rate limit exceeded"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
func BodyLimit(next http.Handler, max int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, max)
		next.ServeHTTP(w, r)
	})
}
func Pagination(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	return page, size
}
func PageBounds(total, page, size int) (int, int) {
	if total == 0 {
		return 0, 0
	}
	start := (page - 1) * size
	if start >= total {
		return total, total
	}
	end := start + size
	if end > total {
		end = total
	}
	return start, end
}
func AddVary(w http.ResponseWriter, value string) {
	old := w.Header().Get("Vary")
	if old == "" {
		w.Header().Set("Vary", value)
	} else {
		w.Header().Set("Vary", old+", "+value)
	}
}
func ETagMatches(r *http.Request, etag string) bool {
	value := r.Header.Get("If-None-Match")
	return value == etag || value == "*"
}
