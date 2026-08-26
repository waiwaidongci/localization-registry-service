package domain

import "testing"

func TestMessageRenderAndLocaleRules(t *testing.T) {
	m, err := ParseMessage("Hello, {name}")
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Render(map[string]any{"name": "Ada"}); got != "Hello, Ada" {
		t.Fatalf("render = %q", got)
	}
	if NormalizeLocale("zh_cn") != "zh-CN" {
		t.Fatal("locale normalization failed")
	}
}

func TestTranslationPlaceholderMismatch(t *testing.T) {
	issues := ValidateTranslation("Hello {name}", "Bonjour {person}")
	if len(issues) == 0 || issues[0].Code != "placeholder_mismatch" {
		t.Fatalf("issues = %#v", issues)
	}
}
