package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
)

type MemoryRepository struct {
	mu          sync.RWMutex
	tenants     map[string]*domain.Tenant
	resources   map[string]*domain.Resource
	validations map[string]*domain.Validation
	releases    map[string]*domain.Release
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{tenants: map[string]*domain.Tenant{}, resources: map[string]*domain.Resource{}, validations: map[string]*domain.Validation{}, releases: map[string]*domain.Release{}}
}
func cloneResource(r *domain.Resource) *domain.Resource {
	c := *r
	c.Entries = map[string]domain.Entry{}
	for k, v := range r.Entries {
		c.Entries[k] = v
	}
	return &c
}
func (m *MemoryRepository) CreateTenant(_ context.Context, t *domain.Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tenants[t.ID]; ok {
		return errors.New("tenant exists")
	}
	c := *t
	m.tenants[t.ID] = &c
	return nil
}
func (m *MemoryRepository) GetTenant(_ context.Context, id string) (*domain.Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tenants[id]
	if !ok {
		return nil, fmt.Errorf("get tenant: %w", domain.ErrNotFound)
	}
	c := *t
	return &c, nil
}
func (m *MemoryRepository) CreateResource(_ context.Context, r *domain.Resource) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.resources[r.ID]; ok {
		return errors.New("resource exists")
	}
	m.resources[r.ID] = cloneResource(r)
	return nil
}
func (m *MemoryRepository) GetResource(_ context.Context, id string) (*domain.Resource, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.resources[id]
	if !ok {
		return nil, fmt.Errorf("get resource: %w", domain.ErrNotFound)
	}
	return cloneResource(r), nil
}
func (m *MemoryRepository) ListResources(_ context.Context, tenant string) ([]domain.Resource, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Resource, 0)
	for _, r := range m.resources {
		if tenant == "" || r.TenantID == tenant {
			out = append(out, *cloneResource(r))
		}
	}
	return out, nil
}
func (m *MemoryRepository) SaveResource(_ context.Context, r *domain.Resource) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.resources[r.ID]; !ok {
		return errors.New("resource not found")
	}
	m.resources[r.ID] = cloneResource(r)
	return nil
}
func (m *MemoryRepository) DeleteResource(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.resources[id]; !ok {
		return errors.New("resource not found")
	}
	delete(m.resources, id)
	delete(m.validations, id)
	return nil
}
func (m *MemoryRepository) DeleteEntry(_ context.Context, id, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.resources[id]
	if !ok {
		return errors.New("resource not found")
	}
	if _, ok := r.Entries[key]; !ok {
		return errors.New("entry not found")
	}
	delete(r.Entries, key)
	r.Version++
	r.RecalculateETag()
	return nil
}
func (m *MemoryRepository) ListEntries(_ context.Context, id string) ([]domain.Entry, error) {
	r, e := m.GetResource(context.Background(), id)
	if e != nil {
		return nil, e
	}
	out := make([]domain.Entry, 0, len(r.Entries))
	for _, v := range r.Entries {
		out = append(out, v)
	}
	return out, nil
}
func (m *MemoryRepository) SaveValidation(_ context.Context, v *domain.Validation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := *v
	c.Issues = append([]domain.Issue(nil), v.Issues...)
	m.validations[v.ResourceID] = &c
	return nil
}
func (m *MemoryRepository) LatestValidation(_ context.Context, id string) (*domain.Validation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.validations[id]
	if !ok {
		return nil, errors.New("validation not found")
	}
	c := *v
	c.Issues = append([]domain.Issue(nil), v.Issues...)
	return &c, nil
}
func (m *MemoryRepository) SaveRelease(_ context.Context, r *domain.Release) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := *r
	m.releases[r.ID] = &c
	return nil
}
func (m *MemoryRepository) GetRelease(_ context.Context, id, key string) (*domain.Release, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.releases[id+":"+key]
	if !ok {
		return nil, errors.New("release not found")
	}
	c := *r
	return &c, nil
}

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{data: map[string][]byte{}} }
func (m *MemoryStore) Put(_ context.Context, k string, b []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[k] = append([]byte(nil), b...)
	return nil
}
func (m *MemoryStore) Get(_ context.Context, k string) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.data[k]
	if !ok {
		return nil, errors.New("object not found")
	}
	return append([]byte(nil), b...), nil
}

type MemoryBus struct {
	mu     sync.Mutex
	events []string
}

func NewMemoryBus() *MemoryBus { return &MemoryBus{} }
func (b *MemoryBus) Publish(_ context.Context, topic string, v any) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = append(b.events, topic)
	return nil
}
