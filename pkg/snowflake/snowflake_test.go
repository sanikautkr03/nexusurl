package snowflake

import (
	"testing"
)

func TestSnowflakeGenerator(t *testing.T) {
	gen := NewGenerator(1)
	id1 := gen.NextID()
	id2 := gen.NextID()
	if id2 <= id1 {
		t.Fatalf("expected incremental snowflake IDs, got %d then %d", id1, id2)
	}
}
