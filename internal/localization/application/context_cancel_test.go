package application

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
	"github.com/ali/go-0821/localization-registry-service/internal/localization/infrastructure"
)

type cancelAwareRepo struct {
	domain.Repository
	mu    sync.Mutex
	calls int
	ctxErr bool
}

func (r *cancelAwareRepo) GetResource(ctx context.Context, id string) (*domain.Resource, error) {
	r.mu.Lock()
	r.calls++
	if ctx.Err() != nil {
		r.ctxErr = true
	}
	r.mu.Unlock()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return r.Repository.GetResource(ctx, id)
}

func newCancelAwareService() (*Service, *cancelAwareRepo) {
	repo := &cancelAwareRepo{Repository: infrastructure.NewMemoryRepository()}
	s := NewService(repo, infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	return s, repo
}

func TestParallelCompileHonorsCancellation(t *testing.T) {
	s := NewService(infrastructure.NewMemoryRepository(), infrastructure.NewMemoryStore(), infrastructure.NewMemoryBus())
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := ParallelCompile(ctx, s, []string{res.ID}, 2)
	if len(got) != 0 {
		t.Fatalf("expected no results after cancellation, got %d", len(got))
	}
}

func TestCompileManyHonorsCancellation(t *testing.T) {
	s, _ := newCancelAwareService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := s.CompileMany(ctx, []string{res.ID})
	if len(got) != 0 {
		t.Fatalf("expected no results after cancellation, got %d", len(got))
	}
}

func TestWorkerStopsOnCancellation(t *testing.T) {
	s, _ := newCancelAwareService()
	ctx, cancel := context.WithCancel(context.Background())
	w := NewWorker(s, 1)
	w.Start(ctx)
	cancel()
	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		w.Stop()
		t.Fatal("worker did not stop on cancellation")
	}
	w.Stop()
}

func TestWorkerHandlePropagatesContext(t *testing.T) {
	s, repo := newCancelAwareService()
	tenant, _ := s.CreateTenant(context.Background(), "tenant")
	res, _ := s.CreateResource(context.Background(), tenant.ID, "en-US")
	ctx, cancel := context.WithCancel(context.Background())
	w := NewWorker(s, 1)
	cancel()
	w.handle(ctx, Job{ResourceID: res.ID, Kind: "compile"})
	repo.mu.Lock()
	gotCtxErr := repo.ctxErr
	repo.mu.Unlock()
	if !gotCtxErr {
		t.Fatal("handle did not propagate the canceled context")
	}
}
