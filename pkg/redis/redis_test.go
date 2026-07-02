package redis

import (
	"testing"
)

func TestConnectInvalid(t *testing.T) {
	_, err := Connect("", "", 0)
	if err == nil {
		t.Fatal("expected error for empty redis address")
	}
}
