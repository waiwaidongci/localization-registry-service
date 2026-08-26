package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecovererReturnsInternalServerError(t *testing.T) {
	panicHandler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	Middleware{}.recoverer(panicHandler).ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestRequestIDGeneratesUniqueID(t *testing.T) {
	var seen []string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, w.Header().Get("X-Request-ID"))
	})
	h := Middleware{}.requestID(next)
	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)
		h.ServeHTTP(rec, req)
	}
	if seen[0] == "" || seen[0] == seen[1] {
		t.Fatalf("request ids should be non-empty and unique, got %v", seen)
	}
}

func TestMetricsIncIncrementsCounter(t *testing.T) {
	m := NewMetrics()
	m.Inc("foo")
	m.Inc("foo")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	m.Handler(rec, req)
	if !strings.Contains(rec.Body.String(), "foo 2") {
		t.Fatalf("expected foo 2 in output, got %q", rec.Body.String())
	}
}

func TestMetricsHandlerFormatsCounters(t *testing.T) {
	m := NewMetrics()
	m.Inc("bar")
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	m.Handler(rec, req)
	if !strings.Contains(rec.Body.String(), "bar 1") {
		t.Fatalf("expected bar 1 in output, got %q", rec.Body.String())
	}
}
