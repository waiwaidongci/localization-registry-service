package domain

import (
	"reflect"
	"testing"
)

func TestParseOptionsInitializesMap(t *testing.T) {
	got := parseOptions("one{# item} other{# items}")
	if got == nil {
		t.Fatal("parseOptions returned a nil map")
	}
	if got["one"] != "# item" {
		t.Fatalf("one = %q", got["one"])
	}
}

func TestValidateCategoriesInitializesAllowed(t *testing.T) {
	m, err := ParseMessage("{count, plural, one{# item} other{# items}}")
	if err != nil {
		t.Fatal(err)
	}
	issues := ValidateCategories("fr", m)
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
}

func TestNormalizeLocaleReturnsNormalized(t *testing.T) {
	if got := NormalizeLocale("zh_cn"); got != "zh-CN" {
		t.Fatalf("normalized = %q", got)
	}
}

func TestLocaleFallbackChainReturnsChain(t *testing.T) {
	got := LocaleFallbackChain("zh-CN")
	if !reflect.DeepEqual(got, []string{"zh-CN", "zh"}) {
		t.Fatalf("chain = %v", got)
	}
}
