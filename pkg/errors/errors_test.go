package errors

import "testing"

func TestNewAndIs(t *testing.T) {
	err := New(ValidationError, "invalid payload", nil)
	if !Is(err, ValidationError) {
		t.Fatalf("expected ValidationError, got %v", err)
	}

	wrapped := Wrap(DatabaseError, "query failed", err)
	if !Is(wrapped, DatabaseError) {
		t.Fatalf("expected DatabaseError, got %v", wrapped)
	}
}
