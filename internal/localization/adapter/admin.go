package adapter

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/application"
	"github.com/ali/go-0821/localization-registry-service/internal/platform/httpx"
)

func (h *Handler) admin(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 || parts[2] != "resources" {
		httpx.Error(w, r, 404, application.ErrNotFound)
		return
	}
	id := parts[3]
	switch parts[4] {
	case "withdraw":
		if r.Method != "POST" {
			httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
			return
		}
		if err := h.svc.Withdraw(r.Context(), id); err != nil {
			httpx.Error(w, r, 400, err)
			return
		}
		r2, _ := h.svc.GetResource(r.Context(), id)
		httpx.JSON(w, 200, map[string]string{"status": r2.Status})
	case "info":
		if r.Method != "GET" {
			httpx.Error(w, r, 405, fmt.Errorf("method not allowed"))
			return
		}
		httpx.JSON(w, 200, map[string]string{"info": h.svc.ReleaseInfo(r.Context(), id)})
	default:
		httpx.Error(w, r, 404, application.ErrNotFound)
	}
}
func ParseChannel(r *http.Request) string {
	channel := r.URL.Query().Get("channel")
	if channel == "" {
		channel = "stable"
	}
	return channel
}
func AcceptsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json") || r.Header.Get("Accept") == ""
}
func SetCacheHeaders(w http.ResponseWriter, etag string) {
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Header().Set("ETag", etag)
}
func NoStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
