package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("SERVICE_NAME")
	os.Unsetenv("REQUEST_TIMEOUT")
	config, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if config.ServiceName != "nexusurl" {
		t.Fatalf("expected default service name nexusurl, got %s", config.ServiceName)
	}
	if config.RequestTimeout != 30*time.Second {
		t.Fatalf("expected default timeout 30s, got %v", config.RequestTimeout)
	}
}
