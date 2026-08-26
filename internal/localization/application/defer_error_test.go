package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/infrastructure"
)

func newService() *Service {
	return NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
}

func TestImportJSONReturnsDecodeError(t *testing.T) {
	s := newService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	if _, err := s.ImportJSON(context.Background(), res.ID, strings.NewReader("{not-json")); err == nil {
		t.Fatal("expected a decode error for malformed JSON")
	}
}

func TestImportPropertiesKeepsScanError(t *testing.T) {
	s := newService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	long := strings.Repeat("x", 70*1024)
	if _, err := s.ImportProperties(context.Background(), res.ID, strings.NewReader(long)); err == nil {
		t.Fatal("expected a scanner error for an oversized line")
	}
}

func TestRollbackMissingSnapshotReturnsError(t *testing.T) {
	s := newService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	if err := s.Rollback(context.Background(), res.ID, 99); err == nil {
		t.Fatal("expected an error for a missing version snapshot")
	}
}

func TestWithdrawNonPublishedReturnsError(t *testing.T) {
	s := newService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	if err := s.Withdraw(context.Background(), res.ID); err == nil {
		t.Fatal("expected an error when withdrawing a draft resource")
	}
}

func TestImportJSONReturnsRejectedError(t *testing.T) {
	s := newService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	if _, err := s.ImportJSON(context.Background(), res.ID, strings.NewReader(`{"bad key!":"value"}`)); err == nil {
		t.Fatal("expected an error when an entry is rejected")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestExportReturnsEncodeError(t *testing.T) {
	s := newService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	_, _ = s.UpsertEntry(context.Background(), res.ID, domain.Entry{Key: "hello", Template: "Hello"})
	_, _ = s.Compile(context.Background(), res.ID)
	_, _ = s.Publish(context.Background(), res.ID, "stable")
	if err := s.Export(context.Background(), res.ID, failingWriter{}); err == nil {
		t.Fatal("expected an error when the writer fails")
	}
}
