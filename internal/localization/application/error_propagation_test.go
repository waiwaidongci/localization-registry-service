package application

import (
	"context"
	"errors"
	"testing"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/infrastructure"
)

func TestGetResourceWrapsNotFoundSentinel(t *testing.T) {
	ctx := context.Background()
	s := NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	if _, err := s.GetResource(ctx, "missing"); err == nil {
		t.Fatal("expected an error for a missing resource")
	} else if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound in the chain, got %v", err)
	}
}

func TestCreateResourceMissingTenantWrapsNotFound(t *testing.T) {
	ctx := context.Background()
	s := NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	if _, err := s.CreateResource(ctx, "missing-tenant", "en-US"); err == nil {
		t.Fatal("expected an error for a missing tenant")
	} else if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound in the chain, got %v", err)
	}
}

func TestPublishRequiresValidationSentinel(t *testing.T) {
	ctx := context.Background()
	s := NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	tenant, err := s.CreateTenant(ctx, "tenant")
	if err != nil {
		t.Fatal(err)
	}
	res, err := s.CreateResource(ctx, tenant.ID, "en-US")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Publish(ctx, res.ID, "stable"); err == nil {
		t.Fatal("expected a validation error")
	} else if !errors.Is(err, domain.ErrValidationRequired) {
		t.Fatalf("expected ErrValidationRequired in the chain, got %v", err)
	}
}
