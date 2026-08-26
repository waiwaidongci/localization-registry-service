package domain

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Compiler struct {
	Glossary           Glossary
	RequireDescription bool
	Fallback           map[string]string
}

func (c Compiler) Compile(entries map[string]Entry) ([]byte, Validation) {
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	v := Validation{OK: true}
	out := map[string]string{}
	for _, k := range keys {
		e := entries[k]
		if c.RequireDescription && strings.TrimSpace(e.Description) == "" {
			v.OK = false
			v.Issues = append(v.Issues, Issue{Key: k, Code: "description_missing", Detail: "description is required", Severity: "warning"})
		}
		if _, err := ParseMessage(e.Template); err != nil {
			v.OK = false
			v.Issues = append(v.Issues, Issue{Key: k, Code: "icu_invalid", Detail: err.Error(), Severity: "error"})
		}
		v.Issues = append(v.Issues, c.Glossary.Check(e.Template)...)
		out[k] = e.Template
	}
	data, _ := json.Marshal(out)
	return data, v
}
func (c Compiler) Diff(old, new map[string]Entry) map[string][]string {
	d := map[string][]string{"added": {}, "changed": {}, "removed": {}}
	for k, e := range new {
		oldE, ok := old[k]
		if !ok {
			d["added"] = append(d["added"], k)
		} else if oldE.Template != e.Template {
			d["changed"] = append(d["changed"], k)
		}
	}
	for k := range old {
		if _, ok := new[k]; !ok {
			d["removed"] = append(d["removed"], k)
		}
	}
	for _, x := range d {
		sort.Strings(x)
	}
	return d
}
func (c Compiler) Merge(base, overlay map[string]Entry) map[string]Entry {
	out := make(map[string]Entry, len(base)+len(overlay))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overlay {
		out[k] = v
	}
	return out
}
func (c Compiler) FallbackEntry(key string) (Entry, bool) {
	e, ok := c.Fallback[key]
	if !ok {
		return Entry{}, false
	}
	return Entry{Key: key, Template: e}, true
}
func ValidatePlural(e Entry) error {
	m, err := ParseMessage(e.Template)
	if err != nil {
		return err
	}
	for _, s := range m.Segments {
		if s.Kind == "plural" || s.Kind == "selectordinal" {
			if _, ok := s.Options["other"]; !ok {
				return fmt.Errorf("%s lacks other branch", e.Key)
			}
		}
	}
	return nil
}
