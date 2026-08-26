package httpx

import (
	"net/http"
	"sync"
)

type Metrics struct {
	mu       sync.Mutex
	counters map[string]int64
}

func NewMetrics() *Metrics         { return &Metrics{counters: map[string]int64{}} }
func (m *Metrics) Inc(name string) { m.mu.Lock(); m.counters[name]++; m.mu.Unlock() }
func (m *Metrics) Handler(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	for k, v := range m.counters {
		_, _ = w.Write([]byte(k + " " + itoa(v) + "\n"))
	}
}
func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	b := make([]byte, 0, 20)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
