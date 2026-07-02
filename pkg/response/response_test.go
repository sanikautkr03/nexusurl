package response

import (
	"reflect"
	"testing"
)

func TestSuccessResponse(t *testing.T) {
	payload := map[string]string{"hello": "world"}
	env := SuccessResponse(payload)

	if !env.Success {
		t.Fatal("expected success to be true")
	}
	if !reflect.DeepEqual(env.Data, payload) {
		t.Fatalf("expected data %v, got %v", payload, env.Data)
	}
	if env.Error != nil {
		t.Fatal("expected error to be nil")
	}
}
