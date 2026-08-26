package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"testing"
)

func TestPlaceholdersKeepsOrder(t *testing.T) {
	got := Placeholders("Hello {name} and {age}")
	if !reflect.DeepEqual(got, []string{"name", "age"}) {
		t.Fatalf("placeholders = %v", got)
	}
}

func TestSameSetDoesNotMutateInput(t *testing.T) {
	a := []string{"b", "a"}
	b := []string{"a", "b"}
	_ = SameSet(a, b)
	if !reflect.DeepEqual(a, []string{"b", "a"}) {
		t.Fatalf("a was mutated: %v", a)
	}
	if !reflect.DeepEqual(b, []string{"a", "b"}) {
		t.Fatalf("b was mutated: %v", b)
	}
}

func TestRecalculateETagUsesSortedKeys(t *testing.T) {
	r := Resource{Entries: map[string]Entry{"b": {Key: "b", Template: "B"}, "a": {Key: "a", Template: "A"}}}
	r.RecalculateETag()
	h := sha256.New()
	fmt.Fprintf(h, "a=A\n")
	fmt.Fprintf(h, "b=B\n")
	want := hex.EncodeToString(h.Sum(nil))
	if r.ETag != want {
		t.Fatalf("etag = %q, want %q", r.ETag, want)
	}
}

func TestSortedEntryKeysReturnsSorted(t *testing.T) {
	got := SortedEntryKeys(map[string]Entry{"b": {Key: "b"}, "a": {Key: "a"}})
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("keys = %v", got)
	}
}
