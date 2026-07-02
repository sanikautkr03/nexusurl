package tracing

import (
	"context"
	"testing"
)

func TestNewTracerProvider(t *testing.T) {
	provider, err := NewTracerProvider("test-service")
	if err != nil {
		t.Fatalf("unexpected error creating tracer provider: %v", err)
	}
	if provider == nil {
		t.Fatal("expected tracer provider")
	}
	if err := Shutdown(context.Background(), provider); err != nil {
		t.Fatalf("unexpected shutdown error: %v", err)
	}
}
