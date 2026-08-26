package infrastructure

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Lock interface {
	Acquire(context.Context, string) (func(), error)
}
type LocalLock struct {
	mu   sync.Mutex
	held map[string]bool
}

func NewLocalLock() *LocalLock { return &LocalLock{held: map[string]bool{}} }
func (l *LocalLock) Acquire(ctx context.Context, key string) (func(), error) {
	for {
		l.mu.Lock()
		if !l.held[key] {
			l.held[key] = true
			l.mu.Unlock()
			return func() { l.mu.Lock(); delete(l.held, key); l.mu.Unlock() }, nil
		}
		l.mu.Unlock()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

type HealthChecker interface{ Ping(context.Context) error }
type StaticHealth struct{ Ready bool }

func (h StaticHealth) Ping(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !h.Ready {
		return errors.New("dependency not ready")
	}
	return nil
}

type AuditRecord struct {
	Topic  string
	Fields map[string]string
}
type AuditSink struct {
	mu      sync.Mutex
	records []AuditRecord
}

func (a *AuditSink) Append(ctx context.Context, r AuditRecord) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	a.mu.Lock()
	a.records = append(a.records, r)
	a.mu.Unlock()
	return nil
}
func (a *AuditSink) List() []AuditRecord {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]AuditRecord, len(a.records))
	copy(out, a.records)
	return out
}
