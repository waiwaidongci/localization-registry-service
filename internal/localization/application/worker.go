package application

import (
	"context"
	"sync"
	"time"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
)

type Job struct {
	ResourceID  string
	Kind        string
	RequestedAt time.Time
}
type Worker struct {
	svc   *Service
	queue chan Job
	done  chan struct{}
	wg    sync.WaitGroup
}

func NewWorker(s *Service, size int) *Worker {
	if size < 1 {
		size = 1
	}
	return &Worker{svc: s, queue: make(chan Job, size), done: make(chan struct{})}
}
func (w *Worker) Start(ctx context.Context) {
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-w.done:
				return
			case j := <-w.queue:
				w.handle(ctx, j)
			}
		}
	}()
}
func (w *Worker) Stop() { close(w.done); w.wg.Wait() }
func (w *Worker) Enqueue(j Job) bool {
	select {
	case w.queue <- j:
		return true
	default:
		return false
	}
}
func (w *Worker) handle(ctx context.Context, j Job) {
	switch j.Kind {
	case "compile":
		_, _ = w.svc.Compile(ctx, j.ResourceID)
	case "publish":
		_, _ = w.svc.Publish(ctx, j.ResourceID, "stable")
	}
}

type Validator struct{ Repo domain.Repository }

func (v Validator) Validate(ctx context.Context, id string) (domain.Validation, error) {
	r, e := v.Repo.GetResource(ctx, id)
	if e != nil {
		return domain.Validation{}, e
	}
	x := domain.Validation{ResourceID: id, Version: r.Version, OK: true, CheckedAt: time.Now()}
	for _, entry := range r.Entries {
		for _, i := range domain.ValidateTranslation(entry.Template, entry.Template) {
			x.Issues = append(x.Issues, i)
		}
	}
	if len(x.Issues) > 0 {
		x.OK = false
	}
	return x, nil
}
func RetryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 8 {
		attempt = 8
	}
	return time.Duration(1<<attempt) * 100 * time.Millisecond
}
func ShouldRetry(err error, attempt int) bool { return err != nil && attempt < 5 }
