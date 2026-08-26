package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
)

type Lifecycle struct {
	mu     sync.Mutex
	states map[string]string
}

func NewLifecycle() *Lifecycle { return &Lifecycle{states: map[string]string{}} }
func (l *Lifecycle) Transition(id, next string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	current := l.states[id]
	if current == "" {
		current = "draft"
	}
	if !validTransition(current, next) {
		return fmt.Errorf("cannot transition %s from %s", next, current)
	}
	l.states[id] = next
	return nil
}
func validTransition(from, to string) bool {
	switch from {
	case "draft":
		return to == "validating" || to == "archived"
	case "validating":
		return to == "validated" || to == "draft"
	case "validated":
		return to == "published" || to == "draft"
	case "published":
		return to == "withdrawn" || to == "archived"
	case "withdrawn":
		return to == "published" || to == "archived"
	default:
		return false
	}
}
func (l *Lifecycle) State(id string) string { l.mu.Lock(); defer l.mu.Unlock(); return l.states[id] }
func (l *Lifecycle) Snapshot() map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]string{}
	for k, v := range l.states {
		out[k] = v
	}
	return out
}

type RetentionPolicy struct {
	KeepVersions int
	MaxAge       time.Duration
}

func (p RetentionPolicy) ShouldDelete(created, now time.Time, version, total int) bool {
	if p.KeepVersions > 0 && version > total-p.KeepVersions {
		return false
	}
	if p.MaxAge > 0 && now.Sub(created) > p.MaxAge {
		return true
	}
	return false
}
func (s *Service) Withdraw(ctx context.Context, id string) error {
	r, e := s.repo.GetResource(ctx, id)
	if e != nil {
		return e
	}
	if r.Status != "published" {
		return errors.New("only published resources can be withdrawn")
	}
	r.Status = "withdrawn"
	if err := s.repo.SaveResource(ctx, r); err != nil {
		return err
	}
	_ = s.events.Publish(ctx, "resource.withdrawn", r)
	return nil
}
func (s *Service) Rollback(ctx context.Context, id string, version int) error {
	r, e := s.repo.GetResource(ctx, id)
	if e != nil {
		return e
	}
	s.historyMu.RLock()
	snapshot, ok := s.history[id][version]
	s.historyMu.RUnlock()
	if !ok {
		return errors.New("published version snapshot not found")
	}
	r.Entries = map[string]domain.Entry{}
	for key, entry := range snapshot {
		r.Entries[key] = entry
	}
	r.Version++
	r.Status = "published"
	r.RecalculateETag()
	return s.repo.SaveResource(ctx, r)
}
func (s *Service) ReleaseInfo(ctx context.Context, id string) string {
	r, e := s.repo.GetResource(ctx, id)
	if e != nil {
		return e.Error()
	}
	return fmt.Sprintf("%s:%d:%s", r.ID, r.Version, r.Status)
}
func ValidateRelease(r domain.Release) error {
	if r.ResourceID == "" || r.Channel == "" {
		return errors.New("release requires resource and channel")
	}
	if r.Version < 1 {
		return errors.New("release version must be positive")
	}
	return nil
}
