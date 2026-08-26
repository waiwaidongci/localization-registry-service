package adapter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/application"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/infrastructure"
)

func TestAdminWithdrawReflectsState(t *testing.T) {
	svc := application.NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	ctx := context.Background()
	tenant, _ := svc.CreateTenant(ctx, "tenant")
	res, _ := svc.CreateResource(ctx, tenant.ID, "en-US")
	_, _ = svc.UpsertEntry(ctx, res.ID, domain.Entry{Key: "hello", Template: "Hello"})
	_, _ = svc.Compile(ctx, res.ID)
	_, _ = svc.Publish(ctx, res.ID, "stable")
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.Routes(mux)
	req := httptest.NewRequest("POST", "/v1/admin/resources/"+res.ID+"/withdraw", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "withdrawn" {
		t.Fatalf("status = %q", body["status"])
	}
}
