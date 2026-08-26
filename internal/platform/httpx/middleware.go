package httpx

import (
	"context"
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
			id = fmt.Sprintf("req-%d", time.Now().UnixNano())
		}
		w.Header().Set("X-Request-ID", id)
		ctx := WithRequestID(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func (m Middleware) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if m.Logger != nil {
			m.Logger.Info("http_request", map[string]any{"method": r.Method, "path": r.URL.Path, "duration_ms": time.Since(start).Milliseconds(), "request_id": ContextRequestID(r.Context())})
		}
		if m.Metrics != nil {
			m.Metrics.Inc("http_requests_total")
		}
	})
}
func (m Middleware) timeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		done := make(chan struct{})
		go func() {
			defer close(done)
			next.ServeHTTP(w, r.WithContext(ctx))
		}()
		select {
		case <-done:
		case <-ctx.Done():
			if ctx.Err() == context.DeadlineExceeded {
				Error(w, r, 503, fmt.Errorf("request timeout"))
			}
		}
	})
}
func (m Middleware) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				Error(w, r, 500, fmt.Errorf("internal server error"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
func RequestID(r *http.Request) string { return ContextRequestID(r.Context()) }
