package domain

import (
	"fmt"
	"strings"
)

type Glossary struct {
	Terms         map[string]Term
	CaseSensitive bool
}

func NewGlossary(terms []Term, sensitive bool) Glossary {
	g := Glossary{Terms: map[string]Term{}, CaseSensitive: sensitive}
	for _, t := range terms {
		g.Terms[t.Source] = t
	}
	return g
}
func (g Glossary) Check(text string) []Issue {
	var issues []Issue
	for src, t := range g.Terms {
		hay, needle := text, src
		if !g.CaseSensitive {
			hay, needle = strings.ToLower(hay), strings.ToLower(needle)
		}
		if strings.Contains(hay, needle) {
			issues = append(issues, Issue{Code: "forbidden_term", Detail: fmt.Sprintf("term %q must be replaced", t.Source), Severity: "warning"})
		}
	}
	return issues
}
func (g Glossary) Replace(text string) string {
	for src, t := range g.Terms {
		if g.CaseSensitive {
			text = strings.ReplaceAll(text, src, t.Forbidden)
		} else {
			text = replaceFold(text, src, t.Forbidden)
		}
	}
	return text
}
func replaceFold(text, needle, repl string) string {
	if needle == "" {
		return text
	}
	lower := strings.ToLower(text)
	n := strings.ToLower(needle)
	i := strings.Index(lower, n)
	if i < 0 {
		return text
	}
	return text[:i] + repl
}
func ValidateGlossary(g Glossary, entries []Entry) []Issue {
	var out []Issue
	for _, e := range entries {
		for _, i := range g.Check(e.Template) {
			i.Key = e.Key
			out = append(out, i)
		}
	}
	return out
}
func MergeGlossaries(base, override Glossary) Glossary {
	out := base
	for k, v := range override.Terms {
		out.Terms[k] = v
	}
	return out
}
