package domain

import "time"

type Event struct {
	ID         string            `json:"id"`
	Type       string            `json:"type"`
	ResourceID string            `json:"resource_id"`
	TenantID   string            `json:"tenant_id"`
	Version    int               `json:"version"`
	At         time.Time         `json:"at"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

func NewEvent(id, typ string, r Resource) Event {
	return Event{ID: id, Type: typ, ResourceID: r.ID, TenantID: r.TenantID, Version: r.Version, At: time.Now(), Metadata: map[string]string{"locale": r.Locale, "status": r.Status}}
}
func (e Event) Valid() bool { return e.ID != "" && e.Type != "" && e.ResourceID != "" && e.Version > 0 }
func (e Event) IsPublication() bool {
	return e.Type == "resource.published" || e.Type == "resource.withdrawn"
}
func (e Event) IsValidation() bool {
	return e.Type == "resource.validated" || e.Type == "resource.validation_failed"
}
func (e Event) Key() string          { return e.ResourceID + ":" + e.Type }
func (e Event) HasTenant() bool      { return e.TenantID != "" }
func (e Event) Locale() string       { return e.Metadata["locale"] }
func (e Event) Status() string       { return e.Metadata["status"] }
func (e Event) IsFor(id string) bool { return e.ResourceID == id }
