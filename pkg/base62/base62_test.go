package base62

import "testing"

func TestEncodeDecode(t *testing.T) {
	value := int64(12345)
	encoded := Encode(value)
	decoded := Decode(encoded)
	if decoded != value {
		t.Fatalf("expected %d, got %d", value, decoded)
	}
}
