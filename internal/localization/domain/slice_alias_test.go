package domain

import (
	"reflect"
	"testing"
)

func TestGlossaryReplaceKeepsSuffix(t *testing.T) {
	g := NewGlossary([]Term{{Source: "forbidden", Forbidden: "X"}}, false)
	got := g.Replace("hello forbidden world forbidden")
	if got != "hello X world X" {
		t.Fatalf("replace = %q", got)
	}
}

func TestMergeGlossariesDoesNotAliasBase(t *testing.T) {
	base := NewGlossary([]Term{{Source: "a", Forbidden: "x"}}, false)
	override := NewGlossary([]Term{{Source: "b", Forbidden: "y"}}, false)
	_ = MergeGlossaries(base, override)
	if _, ok := base.Terms["b"]; ok {
		t.Fatal("merge mutated the base glossary")
	}
}

func TestCompilerDiffReturnsIndependentLists(t *testing.T) {
	c := Compiler{}
	old := map[string]Entry{"a": {Key: "a", Template: "A"}, "b": {Key: "b", Template: "B"}}
	new := map[string]Entry{"b": {Key: "b", Template: "B"}, "c": {Key: "c", Template: "C"}}
	got := c.Diff(old, new)
	if !reflect.DeepEqual(got["added"], []string{"c"}) {
		t.Fatalf("added = %v", got["added"])
	}
	if !reflect.DeepEqual(got["removed"], []string{"a"}) {
		t.Fatalf("removed = %v", got["removed"])
	}
	if len(got["changed"]) != 0 {
		t.Fatalf("changed = %v", got["changed"])
	}
}

func TestCompilerMergeDoesNotAliasBase(t *testing.T) {
	c := Compiler{}
	base := map[string]Entry{"a": {Key: "a", Template: "A"}}
	overlay := map[string]Entry{"b": {Key: "b", Template: "B"}}
	_ = c.Merge(base, overlay)
	if _, ok := base["b"]; ok {
		t.Fatal("merge mutated the base map")
	}
}
