package pagination

import "testing"

func TestNewPageResponse(t *testing.T) {
	items := []int{1, 2, 3}
	resp := NewPageResponse(items, 10, 1, 3)

	if resp.TotalPages != 4 {
		t.Fatalf("expected 4 total pages, got %d", resp.TotalPages)
	}
}
