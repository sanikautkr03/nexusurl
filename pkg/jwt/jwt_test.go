package jwt

import (
	"testing"
	"time"
)

func TestNewAndParseToken(t *testing.T) {
	secret := "test-secret"
	token, err := NewToken(secret, "user-1", "org-1", "user", []string{"read"}, time.Minute)
	if err != nil {
		t.Fatalf("unexpected error creating token: %v", err)
	}

	claims, err := ParseToken(secret, token)
	if err != nil {
		t.Fatalf("unexpected error parsing token: %v", err)
	}
	if claims.Subject != "user-1" {
		t.Fatalf("expected subject user-1, got %s", claims.Subject)
	}
	if claims.Role != "user" {
		t.Fatalf("expected role user, got %s", claims.Role)
	}
}
