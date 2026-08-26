package application

import (
	"context"
	"strings"
	"testing"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/infrastructure"
)

func TestPublicationRequiresCurrentValidation(t *testing.T) {
	ctx := context.Background()
	s := NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	tenant, err := s.CreateTenant(ctx, "tenant")
	if err != nil {
		t.Fatal(err)
	}
	resource, err := s.CreateResource(ctx, tenant.ID, "en-US")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, resource.ID, "stable"); err == nil {
		t.Fatal("publication should require validation")
	}
	if _, err := s.UpsertEntry(ctx, resource.ID, domain.Entry{Key: "welcome", Template: "Welcome {name}"}); err != nil {
		t.Fatal(err)
	}
	if result, err := s.Compile(ctx, resource.ID); err != nil || !result.OK {
		t.Fatalf("compile: %#v %v", result, err)
	}
	if _, err := s.Publish(ctx, resource.ID, "stable"); err != nil {
		t.Fatal(err)
	}
}

func TestImportAndRollbackRestoresPublishedSnapshot(t *testing.T) {
	ctx := context.Background()
	s := NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	tenant, _ := s.CreateTenant(ctx, "tenant")
	resource, _ := s.CreateResource(ctx, tenant.ID, "en-US")
	if _, err := s.ImportJSON(ctx, resource.ID, strings.NewReader(`{"hello":"Hello"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Compile(ctx, resource.ID); err != nil {
		t.Fatal(err)
	}
	first, _ := s.GetResource(ctx, resource.ID)
	version := first.Version
	if _, err := s.Publish(ctx, resource.ID, "stable"); err != nil {
		t.Fatal(err)
	}
	if err := s.Withdraw(ctx, resource.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertEntry(ctx, resource.ID, domain.Entry{Key: "hello", Template: "Changed"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Compile(ctx, resource.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, resource.ID, "stable"); err != nil {
		t.Fatal(err)
	}
	if err := s.Rollback(ctx, resource.ID, version); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetResource(ctx, resource.ID)
	if got.Entries["hello"].Template != "Hello" {
		t.Fatalf("rollback content=%q", got.Entries["hello"].Template)
	}
}
