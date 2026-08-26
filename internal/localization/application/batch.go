package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
)

type BatchResult struct {
	Total   int            `json:"total"`
	Success int            `json:"success"`
	Failed  int            `json:"failed"`
	Issues  []domain.Issue `json:"issues"`
}

func (s *Service) BatchUpsert(ctx context.Context, id string, entries []domain.Entry) BatchResult {
	out := BatchResult{Total: len(entries)}
	for _, e := range entries {
		if _, err := s.UpsertEntry(ctx, id, e); err != nil {
			out.Failed++
			out.Issues = append(out.Issues, domain.Issue{Key: e.Key, Code: "upsert_failed", Detail: err.Error(), Severity: "error"})
		} else {
			out.Success++
		}
	}
	return out
}
func (s *Service) CompileMany(ctx context.Context, ids []string) []domain.Validation {
	out := make([]domain.Validation, 0, len(ids))
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		if v, err := s.Compile(ctx, id); err == nil {
			out = append(out, *v)
		}
	}
	return out
}
func ParallelCompile(ctx context.Context, s *Service, ids []string, workers int) []domain.Validation {
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan string)
	out := make(chan domain.Validation, len(ids))
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				if ctx.Err() != nil {
					return
				}
				if v, e := s.Compile(ctx, id); e == nil {
					out <- *v
				}
			}
		}()
	}
	go func() {
		for _, id := range ids {
			select {
			case <-ctx.Done():
				close(jobs)
				wg.Wait()
				close(out)
				return
			case jobs <- id:
			}
		}
		close(jobs)
		wg.Wait()
		close(out)
	}()
	var result []domain.Validation
	for v := range out {
		result = append(result, v)
	}
	return result
}
func ExportJSON(ctx context.Context, s *Service, id string) ([]byte, error) {
	r, e := s.ReadContent(ctx, id)
	if e != nil {
		return nil, e
	}
	return marshalContent(r), nil
}
func marshalContent(r *domain.Resource) []byte {
	b := []byte("{")
	first := true
	for k, v := range r.Content() {
		if !first {
			b = append(b, ',')
		}
		first = false
		b = append(b, fmt.Sprintf("%q:%q", k, v)...)
	}
	return append(b, '}')
}
