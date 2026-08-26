package domain

import "strings"

type Quality struct {
	Completeness     float64
	PlaceholderScore float64
	GlossaryHits     int
	Warnings         int
}

func Score(v Validation, total int) Quality {
	q := Quality{}
	if total > 0 {
		q.Completeness = float64(total-len(v.Issues)) / float64(total)
	}
	for _, i := range v.Issues {
		if i.Code == "placeholder_mismatch" {
			q.PlaceholderScore = 0
		}
	}
	if q.PlaceholderScore == 0 && len(v.Issues) == 0 {
		q.PlaceholderScore = 1
	}
	for _, i := range v.Issues {
		if i.Code == "forbidden_term" {
			q.GlossaryHits++
		}
		if i.Severity == "warning" {
			q.Warnings++
		}
	}
	return q
}
func QualityLabel(q Quality) string {
	if q.Completeness >= .99 && q.PlaceholderScore >= .99 && q.GlossaryHits == 0 {
		return "excellent"
	}
	if q.Completeness >= .9 && q.PlaceholderScore >= .9 {
		return "acceptable"
	}
	return "needs_review"
}
func NormalizeText(s string) string { return strings.Join(strings.Fields(s), " ") }
func IsBlank(s string) bool         { return strings.TrimSpace(s) == "" }
func HasUnicode(s string) bool {
	for _, r := range s {
		if r > 127 {
			return true
		}
	}
	return false
}
