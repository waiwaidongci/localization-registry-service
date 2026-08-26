package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Tenant struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
type Locale struct {
	TenantID string `json:"tenant_id"`
	Code     string `json:"code"`
	Fallback string `json:"fallback,omitempty"`
}
type Entry struct {
	Key         string `json:"key"`
	Template    string `json:"template"`
	Description string `json:"description,omitempty"`
}
type Resource struct {
	ID        string           `json:"id"`
	TenantID  string           `json:"tenant_id"`
	Locale    string           `json:"locale"`
	Version   int              `json:"version"`
	Status    string           `json:"status"`
	ETag      string           `json:"etag"`
	Entries   map[string]Entry `json:"entries"`
	CreatedAt time.Time        `json:"created_at"`
}
type Term struct {
	Source    string `json:"source"`
	Forbidden string `json:"forbidden"`
}
type Issue struct {
	Key      string `json:"key"`
	Code     string `json:"code"`
	Detail   string `json:"detail"`
	Severity string `json:"severity"`
}
type Validation struct {
	ResourceID string    `json:"resource_id"`
	Version    int       `json:"version"`
	OK         bool      `json:"ok"`
	Issues     []Issue   `json:"issues"`
	CheckedAt  time.Time `json:"checked_at"`
}
type Release struct {
	ID         string    `json:"id"`
	ResourceID string    `json:"resource_id"`
	Channel    string    `json:"channel"`
	Version    int       `json:"version"`
	State      string    `json:"state"`
	CreatedAt  time.Time `json:"created_at"`
}

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

func ValidateLocale(code string) error {
	p := strings.Split(code, "-")
	if len(p) == 0 || len(p) > 3 || len(p[0]) < 2 {
		return fmt.Errorf("invalid locale %q", code)
	}
	return nil
}
func ValidateEntry(e Entry) error {
	if !keyPattern.MatchString(e.Key) {
		return fmt.Errorf("invalid message key")
	}
	if strings.TrimSpace(e.Template) == "" {
		return fmt.Errorf("template is required")
	}
	return nil
}
func (r *Resource) RecalculateETag() {
	keys := make([]string, 0, len(r.Entries))
	for k := range r.Entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		e := r.Entries[k]
		fmt.Fprintf(h, "%s=%s\n", k, e.Template)
	}
	r.ETag = hex.EncodeToString(h.Sum(nil))
}
func (r Resource) Content() map[string]string {
	out := make(map[string]string, len(r.Entries))
	for k, e := range r.Entries {
		out[k] = e.Template
	}
	return out
}
func Placeholders(s string) []string {
	var out []string
	for i := 0; i < len(s); i++ {
		if s[i] == '{' {
			j := strings.IndexByte(s[i+1:], '}')
			if j >= 0 {
				out = append(out, strings.TrimSpace(s[i+1 : i+1+j]))
				i += j + 1
			}
		}
	}
	return out
}
func SameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	aa := append([]string(nil), a...)
	bb := append([]string(nil), b...)
	sort.Strings(aa)
	sort.Strings(bb)
	for i := range aa {
		if aa[i] != bb[i] {
			return false
		}
	}
	return true
}
