package httpx

import (
	"net/http/httptest"
	"testing"
)

func TestErrorDoesNotPanicOnNil(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Error panicked: %v", r)
		}
	}()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	Error(w, r, 500, nil)
	if w.Code != 500 {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestDecodeHandlesNilBody(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Decode panicked: %v", r)
		}
	}()
	r := httptest.NewRequest("POST", "/", nil)
	r.Body = nil
	var v map[string]string
	if err := Decode(r, &v); err == nil {
		t.Fatal("expected an error for a nil body")
	}
}
