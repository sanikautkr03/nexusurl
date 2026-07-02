package kafka

import "testing"

func TestNewProducerInvalid(t *testing.T) {
	_, err := NewProducer(nil, "topic", "client")
	if err == nil {
		t.Fatal("expected error for missing brokers")
	}
}
