package application

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/ali/go-0821/localization-registry-service/internal/localization/domain"
)

type ImportReport struct {
	Added    int      `json:"added"`
	Updated  int      `json:"updated"`
	Rejected int      `json:"rejected"`
	Errors   []string `json:"errors"`
}

func (s *Service) ImportJSON(ctx context.Context, id string, r io.Reader) (ImportReport, error) {
	var raw map[string]string
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return ImportReport{}, fmt.Errorf("decode import json: %w", err)
	}
	report := ImportReport{}
	for key, text := range raw {
		e := domain.Entry{Key: key, Template: text}
		if _, err := s.UpsertEntry(ctx, id, e); err != nil {
			report.Rejected++
			report.Errors = append(report.Errors, key+": "+err.Error())
		} else {
			report.Added++
		}
	}
	if report.Rejected > 0 {
		return report, fmt.Errorf("import rejected %d entries", report.Rejected)
	}
	return report, nil
}
func (s *Service) ImportProperties(ctx context.Context, id string, r io.Reader) (ImportReport, error) {
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	report := ImportReport{}
	line := 0
	for scan.Scan() {
		line++
		text := strings.TrimSpace(scan.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		parts := strings.SplitN(text, "=", 2)
		if len(parts) != 2 {
			report.Rejected++
			report.Errors = append(report.Errors, fmt.Sprintf("line %d: expected key=value", line))
			continue
		}
		if _, err := s.UpsertEntry(ctx, id, domain.Entry{Key: strings.TrimSpace(parts[0]), Template: strings.TrimSpace(parts[1])}); err != nil {
			report.Rejected++
			report.Errors = append(report.Errors, fmt.Sprintf("line %d: %v", line, err))
		} else {
			report.Added++
		}
	}
	if err := scan.Err(); err != nil {
		return report, fmt.Errorf("scan import properties: %w", err)
	}
	if report.Rejected > 0 {
		return report, fmt.Errorf("import rejected %d entries", report.Rejected)
	}
	return report, nil
}
func (s *Service) Export(ctx context.Context, id string, w io.Writer) error {
	r, err := s.ReadContent(ctx, id)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r.Content()); err != nil {
		return fmt.Errorf("encode export: %w", err)
	}
	return nil
}
func ValidateImport(raw map[string]string) []string {
	var errs []string
	for k, v := range raw {
		if err := domain.ValidateEntry(domain.Entry{Key: k, Template: v}); err != nil {
			errs = append(errs, k+": "+err.Error())
		}
	}
	return errs
}
func NormalizeEntries(entries []domain.Entry) map[string]domain.Entry {
	out := map[string]domain.Entry{}
	for _, e := range entries {
		e.Key = strings.TrimSpace(e.Key)
		e.Template = strings.TrimSpace(e.Template)
		out[e.Key] = e
	}
	return out
}
func MergeImport(base map[string]domain.Entry, incoming []domain.Entry) map[string]domain.Entry {
	out := map[string]domain.Entry{}
	for k, v := range base {
		out[k] = v
	}
	for _, e := range incoming {
		out[e.Key] = e
	}
	return out
}
