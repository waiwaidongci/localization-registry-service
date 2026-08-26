package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"
)

type Middleware struct {
	Metrics *Metrics
	Logger  interface {
		Info(string, map[string]any)
		Error(string, map[string]any)
	}
}

func (m Middleware) Chain(next http.Handler) http.Handler {
	return m.requestID(m.logging(m.timeout(m.recoverer(next))))
}
func (m Middleware) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			b := make([]byte, 16)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set("X-Request-ID", id)
		*r = *r.WithContext(WithRequestID(r.Context(), id))
		next.ServeHTTP(w, r)
	})
}
func (m Middleware) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if m.Logger != nil {
			m.Logger.Info("http_request", map[string]any{"method": r.Method, "path": r.URL.Path, "duration_ms": time.Since(start).Milliseconds(), "request_id": RequestID(r)})
		}
		if m.Metrics != nil {
			m.Metrics.Inc("http_requests_total")
		}
	})
}
func (m Middleware) timeout(next http.Handler) http.Handler {
	return http.TimeoutHandler(next, 10*time.Second, "request timeout")
}
func (m Middleware) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				Error(w, r, 500, fmt.Errorf("internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func RequestID(r *http.Request) string { return ContextRequestID(r.Context()) }
