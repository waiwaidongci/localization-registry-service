package httpx

import (
	"context"
	"testing"
)

func TestContextRequestIDReturnsEmpty(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ContextRequestID panicked: %v", r)
		}
	}()
	if got := ContextRequestID(context.Background()); got != "" {
		t.Fatalf("request id = %q", got)
	}
}

func TestWithRequestIDHandlesNil(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("WithRequestID panicked: %v", r)
		}
	}()
	_ = WithRequestID(nil, "id-1")
}
