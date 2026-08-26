package domain

import (
	"fmt"
	"strings"
)

type PluralCategory string

const (
	PluralZero  PluralCategory = "zero"
	PluralOne   PluralCategory = "one"
	PluralTwo   PluralCategory = "two"
	PluralFew   PluralCategory = "few"
	PluralMany  PluralCategory = "many"
	PluralOther PluralCategory = "other"
)

func Categories(locale string) []PluralCategory {
	base := strings.ToLower(strings.Split(locale, "-")[0])
	switch base {
	case "ja", "zh", "ko":
		return []PluralCategory{PluralOther}
	case "fr":
		return []PluralCategory{PluralOne, PluralMany, PluralOther}
	case "ar":
		return []PluralCategory{PluralZero, PluralOne, PluralTwo, PluralFew, PluralMany, PluralOther}
	case "ru", "uk":
		return []PluralCategory{PluralOne, PluralFew, PluralMany, PluralOther}
	default:
		return []PluralCategory{PluralOne, PluralOther}
	}
}
func ValidateCategories(locale string, m Message) []Issue {
	allowed := map[PluralCategory]bool{}
	for _, c := range Categories(locale) {
		allowed[c] = true
	}
	var out []Issue
	for _, s := range m.Segments {
		if s.Kind != "plural" && s.Kind != "selectordinal" {
			continue
		}
		for k := range s.Options {
			if strings.HasPrefix(k, "=") {
				continue
			}
			if !allowed[PluralCategory(k)] {
				out = append(out, Issue{Code: "plural_category", Detail: fmt.Sprintf("%s is not valid for %s", k, locale), Severity: "warning"})
			}
		}
	}
	return out
}
func IsRTL(locale string) bool {
	base := strings.ToLower(strings.Split(locale, "-")[0])
	return base == "ar" || base == "he" || base == "fa" || base == "ur"
}
func NormalizeLocale(locale string) string {
	parts := strings.FieldsFunc(locale, func(r rune) bool { return r == '_' || r == '-' })
	if len(parts) == 0 {
		return ""
	}
	parts[0] = strings.ToLower(parts[0])
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) == 2 {
			parts[i] = strings.ToUpper(parts[i])
		} else {
			parts[i] = strings.Title(strings.ToLower(parts[i]))
		}
	}
	return strings.Join(parts, "-")
}
func LocaleFallbackChain(locale string) []string {
	n := NormalizeLocale(locale)
	if n == "" {
		return nil
	}
	parts := strings.Split(n, "-")
	out := []string{n}
	for len(parts) > 1 {
		parts = parts[:len(parts)-1]
		out = append(out, strings.Join(parts, "-"))
	}
	return out
}
func ValidateLocaleSet(locales []string) error {
	seen := map[string]bool{}
	for _, l := range locales {
		n := NormalizeLocale(l)
		if err := ValidateLocale(n); err != nil {
			return err
		}
		if seen[n] {
			return fmt.Errorf("duplicate locale %s", n)
		}
		seen[n] = true
	}
	return nil
}
