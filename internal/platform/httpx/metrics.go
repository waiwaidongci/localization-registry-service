package httpx

import (
	"net/http"
	"sync"
)

type Metrics struct {
	mu       sync.Mutex
	counters map[string]int64
}

func NewMetrics() *Metrics          { return &Metrics{counters: map[string]int64{}} }
func (m *Metrics) Inc(name string) { m.mu.Lock(); m.counters[name]++; m.mu.Unlock() }
func (m *Metrics) Handler(w http.ResponseWriter, _ *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	for k, v := range m.counters {
		_, _ = w.Write([]byte(k + " " + itoa(v) + "\n"))
	}
}
func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	pos := len(b)
	neg := v < 0
	for v != 0 {
		pos--
		digit := v % 10
		if digit < 0 {
			digit = -digit
		}
		b[pos] = byte('0' + digit)
		v /= 10
	}
	if neg {
		pos--
		b[pos] = '-'
	}
	return string(b[pos:])
}
