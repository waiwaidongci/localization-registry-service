package domain

import "testing"

func TestPublicationEventClassification(t *testing.T) {
	if !(Event{Type: "resource.withdrawn"}.IsPublication()) {
		t.Fatal("withdrawn event should be classified as publication")
	}
	if !(Event{Type: "resource.published"}.IsPublication()) {
		t.Fatal("published event should be classified as publication")
	}
}

func TestEventValidationClassification(t *testing.T) {
	if !(Event{Type: "resource.validation_failed"}.IsValidation()) {
		t.Fatal("validation_failed event should be classified as validation")
	}
	if !(Event{Type: "resource.validated"}.IsValidation()) {
		t.Fatal("validated event should be classified as validation")
	}
}

func TestQualityLabelReturnsAcceptable(t *testing.T) {
	q := Quality{Completeness: 0.95, PlaceholderScore: 0.95, GlossaryHits: 0}
	if got := QualityLabel(q); got != "acceptable" {
		t.Fatalf("label = %q", got)
	}
}

func TestEventStatusMatchesLifecycle(t *testing.T) {
	e := Event{Metadata: map[string]string{"status": "published"}}
	if got := e.Status(); got != "published" {
		t.Fatalf("status = %q", got)
	}
}

func TestEventLocaleReturnsLocale(t *testing.T) {
	e := Event{Metadata: map[string]string{"locale": "en-US"}}
	if got := e.Locale(); got != "en-US" {
		t.Fatalf("locale = %q", got)
	}
}
