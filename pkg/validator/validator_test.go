package validator

import (
	"testing"
)

type request struct {
	Email string `validate:"required,email"`
}

func TestValidate(t *testing.T) {
	err := Validate(request{Email: "user@example.com"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
