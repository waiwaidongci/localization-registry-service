package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
)

var ErrNotFound = errors.New("resource not found")

type Service struct {
	repo      domain.Repository
	store     domain.ObjectStore
	events    domain.EventBus
	now       func() time.Time
	id        func() string
	historyMu sync.RWMutex
	history   map[string]map[int]map[string]domain.Entry
}

func NewService(r domain.Repository, s domain.ObjectStore, e domain.EventBus) *Service {
	return &Service{repo: r, store: s, events: e, history: map[string]map[int]map[string]domain.Entry{}, now: time.Now, id: func() string { return fmt.Sprintf("id-%d", time.Now().UnixNano()) }}
}
func (s *Service) GetResource(ctx context.Context, id string) (*domain.Resource, error) {
	return s.repo.GetResource(ctx, id)
}
func (s *Service) ListResources(ctx context.Context, tenant string) ([]domain.Resource, error) {
	return s.repo.ListResources(ctx, tenant)
}
func (s *Service) UpdateResource(ctx context.Context, id, locale string) (*domain.Resource, error) {
	r, err := s.repo.GetResource(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status == "published" {
		return nil, errors.New("published resource is immutable")
	}
	if locale != "" {
		if err := domain.ValidateLocale(locale); err != nil {
			return nil, err
		}
		r.Locale = domain.NormalizeLocale(locale)
	}
	r.Version++
	r.RecalculateETag()
	if err := s.repo.SaveResource(ctx, r); err != nil {
		return nil, fmt.Errorf("update resource: %w", err)
	}
	return r, nil
}
func (s *Service) DeleteResource(ctx context.Context, id string) error {
	return s.repo.DeleteResource(ctx, id)
}
func (s *Service) DeleteEntry(ctx context.Context, id, key string) error {
	r, err := s.repo.GetResource(ctx, id)
	if err != nil {
		return err
	}
	if r.Status == "published" {
		return errors.New("published resource is immutable")
	}
	return s.repo.DeleteEntry(ctx, id, key)
}
func (s *Service) CreateTenant(ctx context.Context, name string) (*domain.Tenant, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("tenant name: %w", errors.New("required"))
	}
	t := &domain.Tenant{ID: s.id(), Name: name, CreatedAt: s.now()}
	if err := s.repo.CreateTenant(ctx, t); err != nil {
		return nil, fmt.Errorf("create tenant: %w", err)
	}
	return t, nil
}
func (s *Service) CreateResource(ctx context.Context, tenant, locale string) (*domain.Resource, error) {
	if err := domain.ValidateLocale(locale); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetTenant(ctx, tenant); err != nil {
		return nil, fmt.Errorf("tenant: %w", err)
	}
	r := &domain.Resource{ID: s.id(), TenantID: tenant, Locale: locale, Version: 1, Status: "draft", Entries: map[string]domain.Entry{}, CreatedAt: s.now()}
	r.RecalculateETag()
	if err := s.repo.CreateResource(ctx, r); err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}
	return r, nil
}
func (s *Service) UpsertEntry(ctx context.Context, id string, e domain.Entry) (*domain.Resource, error) {
	if err := domain.ValidateEntry(e); err != nil {
		return nil, err
	}
	r, err := s.repo.GetResource(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get resource: %w", err)
	}
	if r.Status == "published" {
		return nil, errors.New("published resource is immutable")
	}
	if r.Entries == nil {
		r.Entries = map[string]domain.Entry{}
	}
	r.Entries[e.Key] = e
	r.Version++
	r.RecalculateETag()
	if err := s.repo.SaveResource(ctx, r); err != nil {
		return nil, fmt.Errorf("save entry: %w", err)
	}
	return r, nil
}
func (s *Service) Compile(ctx context.Context, id string) (*domain.Validation, error) {
	r, err := s.repo.GetResource(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get resource: %w", err)
	}
	v := &domain.Validation{ResourceID: id, Version: r.Version, CheckedAt: s.now(), OK: true}
	if len(r.Entries) == 0 {
		v.OK = false
		v.Issues = append(v.Issues, domain.Issue{Code: "resource_empty", Detail: "resource must contain at least one entry", Severity: "error"})
	}
	for _, e := range r.Entries {
		message, parseErr := domain.ParseMessage(e.Template)
		if parseErr != nil {
			v.OK = false
			v.Issues = append(v.Issues, domain.Issue{Key: e.Key, Code: "icu_invalid", Detail: parseErr.Error(), Severity: "error"})
		} else {
			for _, issue := range domain.ValidateCategories(r.Locale, message) {
				issue.Key = e.Key
				v.Issues = append(v.Issues, issue)
			}
			if err := domain.ValidatePlural(e); err != nil {
				v.OK = false
				v.Issues = append(v.Issues, domain.Issue{Key: e.Key, Code: "plural_invalid", Detail: err.Error(), Severity: "error"})
			}
		}
		ph := domain.Placeholders(e.Template)
		if strings.Contains(e.Template, "{#") {
			v.OK = false
			v.Issues = append(v.Issues, domain.Issue{Key: e.Key, Code: "invalid_placeholder", Detail: "placeholder cannot start with #", Severity: "error"})
		}
		for _, part := range ph {
			if strings.TrimSpace(part) == "" {
				v.OK = false
				v.Issues = append(v.Issues, domain.Issue{Key: e.Key, Code: "empty_placeholder", Detail: "placeholder is empty", Severity: "error"})
			}
		}
	}
	if err := s.repo.SaveValidation(ctx, v); err != nil {
		return nil, fmt.Errorf("save validation: %w", err)
	}
	if v.OK {
		_ = s.events.Publish(ctx, "resource.validated", r)
	} else {
		_ = s.events.Publish(ctx, "resource.validation_failed", r)
	}
	return v, nil
}
func (s *Service) Publish(ctx context.Context, id, channel string) (*domain.Release, error) {
	if strings.TrimSpace(channel) == "" {
		channel = "stable"
	}
	r, err := s.repo.GetResource(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get resource: %w", err)
	}
	v, err := s.repo.LatestValidation(ctx, id)
	if err != nil {
		return nil, errors.New("successful validation is required before publication")
	}
	if !v.OK || v.Version != r.Version {
		return nil, errors.New("latest validation did not pass for this resource version")
	}
	r.Status = "published"
	if err := s.repo.SaveResource(ctx, r); err != nil {
		return nil, fmt.Errorf("publish resource: %w", err)
	}
	rel := &domain.Release{ID: s.id(), ResourceID: id, Channel: channel, Version: r.Version, State: "active", CreatedAt: s.now()}
	if err := s.repo.SaveRelease(ctx, rel); err != nil {
		return nil, fmt.Errorf("save release: %w", err)
	}
	s.historyMu.Lock()
	if s.history[id] == nil {
		s.history[id] = map[int]map[string]domain.Entry{}
	}
	snapshot := map[string]domain.Entry{}
	for key, entry := range r.Entries {
		snapshot[key] = entry
	}
	s.history[id][r.Version] = snapshot
	s.historyMu.Unlock()
	payload, _ := json.Marshal(r.Content())
	_ = s.store.Put(ctx, "resource/"+id+"/"+channel, payload)
	_ = s.events.Publish(ctx, "resource.published", rel)
	return rel, nil
}
func (s *Service) ReadContent(ctx context.Context, id string) (*domain.Resource, error) {
	r, err := s.repo.GetResource(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get resource: %w", err)
	}
	if r.Status != "published" {
		return nil, errors.New("resource is not published")
	}
	return r, nil
}
