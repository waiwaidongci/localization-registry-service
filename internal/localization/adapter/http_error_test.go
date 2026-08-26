package adapter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/application"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/infrastructure"
)

func TestGetMissingResourceReturnsNotFound(t *testing.T) {
	svc := application.NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.Routes(mux)
	req := httptest.NewRequest("GET", "/v1/resources/missing", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}
