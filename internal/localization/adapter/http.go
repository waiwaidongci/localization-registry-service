package adapter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/application"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
	"github.com/ali/go-0821/localization-registry-service/internal/platform/httpx"
)

type Handler struct{ svc *application.Service }

// httpError writes an appropriate HTTP error response for the given error.
// If err wraps domain.ErrNotFound the status is forced to 404 regardless of
// the fallback status provided by the caller, so that missing resources and
// tenants are never misclassified as server errors.
func httpError(w http.ResponseWriter, r *http.Request, fallback int, err error) {
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, application.ErrNotFound) {
		httpx.Error(w, r, http.StatusNotFound, err)
		return
	}
	httpx.Error(w, r, fallback, err)
}

func NewHandler(s *application.Service) *Handler { return &Handler{svc: s} }
func (h *Handler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("/v1/tenants", h.tenants)
	mux.HandleFunc("/v1/resources", h.resources)
	mux.HandleFunc("/v1/resources/", h.resourceAction)
	mux.HandleFunc("/v1/admin/resources/", h.admin)
}
func (h *Handler) tenants(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, r, 400, err)
		return
	}
	t, err := h.svc.CreateTenant(r.Context(), in.Name)
	if err != nil {
		httpx.Error(w, r, 400, err)
		return
	}
	httpx.JSON(w, 201, t)
}
func (h *Handler) resources(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		items, err := h.svc.ListResources(r.Context(), r.URL.Query().Get("tenant_id"))
		if err != nil {
			httpx.Error(w, r, 500, err)
			return
		}
		httpx.JSON(w, 200, map[string]any{"items": items, "count": len(items)})
		return
	}
	if r.Method != "POST" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	var in struct {
		TenantID string `json:"tenant_id"`
		Locale   string `json:"locale"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, r, 400, err)
		return
	}
	x, err := h.svc.CreateResource(r.Context(), in.TenantID, in.Locale)
	if err != nil {
		httpError(w, r, 400, err)
		return
	}
	httpx.JSON(w, 201, x)
}
func (h *Handler) resourceAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		httpx.Error(w, r, 404, application.ErrNotFound)
		return
	}
	id := parts[2]
	action := ""
	if len(parts) > 3 {
		action = parts[3]
	}
	switch action {
	case "":
		h.resource(w, r, id)
	case "entries":
		if len(parts) > 4 {
			h.entryDelete(w, r, id, parts[4])
		} else {
			h.entry(w, r, id)
		}
	case "compile":
		h.compile(w, r, id)
	case "publish":
		h.publish(w, r, id)
	case "content":
		h.content(w, r, id)
	case "import":
		h.importJSON(w, r, id)
	case "export":
		h.exportJSON(w, r, id)
	case "rollback":
		h.rollback(w, r, id)
	default:
		httpx.Error(w, r, 404, application.ErrNotFound)
	}
}
func (h *Handler) resource(w http.ResponseWriter, r *http.Request, id string) {
	switch r.Method {
	case "GET":
		x, e := h.svc.GetResource(r.Context(), id)
		if e != nil {
			httpError(w, r, 500, e)
			return
		}
		httpx.JSON(w, 200, x)
	case "PATCH":
		var in struct {
			Locale string `json:"locale"`
		}
		if e := httpx.Decode(r, &in); e != nil {
			httpx.Error(w, r, 400, e)
			return
		}
		x, e := h.svc.UpdateResource(r.Context(), id, in.Locale)
		if e != nil {
			httpError(w, r, 400, e)
			return
		}
		httpx.JSON(w, 200, x)
	case "DELETE":
		if e := h.svc.DeleteResource(r.Context(), id); e != nil {
			httpError(w, r, 404, e)
			return
		}
		w.WriteHeader(204)
	default:
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
	}
}
func (h *Handler) entry(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method == "GET" {
		x, e := h.svc.GetResource(r.Context(), id)
		if e != nil {
			httpError(w, r, 404, e)
			return
		}
		items := make([]domain.Entry, 0, len(x.Entries))
		for _, entry := range x.Entries {
			items = append(items, entry)
		}
		httpx.JSON(w, 200, map[string]any{"items": items, "count": len(items)})
		return
	}
	if r.Method != "POST" && r.Method != "PUT" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	var e domain.Entry
	if err := httpx.Decode(r, &e); err != nil {
		httpx.Error(w, r, 400, err)
		return
	}
	x, err := h.svc.UpsertEntry(r.Context(), id, e)
	if err != nil {
		httpError(w, r, 400, err)
		return
	}
	httpx.JSON(w, 200, x)
}
func (h *Handler) entryDelete(w http.ResponseWriter, r *http.Request, id, key string) {
	if r.Method != "DELETE" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	if e := h.svc.DeleteEntry(r.Context(), id, key); e != nil {
		httpError(w, r, 400, e)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) importJSON(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	report, e := h.svc.ImportJSON(r.Context(), id, r.Body)
	if e != nil {
		httpError(w, r, 400, e)
		return
	}
	httpx.JSON(w, 200, report)
}
func (h *Handler) exportJSON(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "GET" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if e := h.svc.Export(r.Context(), id, w); e != nil {
		httpError(w, r, 400, e)
	}
}
func (h *Handler) rollback(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	var in struct {
		Version int `json:"version"`
	}
	if e := httpx.Decode(r, &in); e != nil {
		httpx.Error(w, r, 400, e)
		return
	}
	if e := h.svc.Rollback(r.Context(), id, in.Version); e != nil {
		httpError(w, r, 400, e)
		return
	}
	x, _ := h.svc.GetResource(r.Context(), id)
	httpx.JSON(w, 200, x)
}
func (h *Handler) compile(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	v, err := h.svc.Compile(r.Context(), id)
	if err != nil {
		httpError(w, r, 400, err)
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) publish(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "POST" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	var in struct {
		Channel string `json:"channel"`
	}
	_ = httpx.Decode(r, &in)
	rel, err := h.svc.Publish(r.Context(), id, in.Channel)
	if err != nil {
		httpError(w, r, 400, err)
		return
	}
	httpx.JSON(w, 200, rel)
}
func (h *Handler) content(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != "GET" {
		httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
		return
	}
	res, err := h.svc.ReadContent(r.Context(), id)
	if err != nil {
		httpError(w, r, 404, err)
		return
	}
	etag := res.ETag
	w.Header().Set("ETag", etag)
	if strings.Trim(r.Header.Get("If-None-Match"), "\"") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body, _ := json.Marshal(res.Content())
	sum := sha256.Sum256(body)
	if etag == "" {
		etag = hex.EncodeToString(sum[:])
	}
	httpx.JSON(w, 200, map[string]any{"resource_id": id, "locale": res.Locale, "version": res.Version, "etag": etag, "messages": res.Content()})
}
