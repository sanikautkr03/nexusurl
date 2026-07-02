package logger

import "testing"

func TestNewLogger(t *testing.T) {
	logger, err := New("test-service")
	if err != nil {
		t.Fatalf("expected logger to initialize, got error: %v", err)
	}
	defer logger.Sync()
}
