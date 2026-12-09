package task

import "testing"

func TestNormalizeCompletedTaskPage(t *testing.T) {
	tests := []struct {
		offsetIn, limitIn   int
		offsetOut, limitOut int
	}{
		{0, 0, 0, 50},
		{100, 100, 100, 100},
		{-5, 200, 0, 200},
		{20, 201, 20, 50},
		{50, -1, 50, 50},
	}
	for _, tt := range tests {
		offset, limit := normalizeCompletedTaskPage(tt.offsetIn, tt.limitIn)
		if offset != tt.offsetOut || limit != tt.limitOut {
			t.Fatalf("offset=%d limit=%d: got (%d,%d) want (%d,%d)",
				tt.offsetIn, tt.limitIn, offset, limit, tt.offsetOut, tt.limitOut)
		}
	}
}

func TestCompletedTaskPageMeta(t *testing.T) {
	hasMore, next := completedTaskPageMeta(0, 150, 100)
	if !hasMore || next != 100 {
		t.Fatalf("first page: hasMore=%v next=%d want true/100", hasMore, next)
	}
	hasMore, next = completedTaskPageMeta(100, 150, 50)
	if hasMore || next != 0 {
		t.Fatalf("last page: hasMore=%v next=%d want false/0", hasMore, next)
	}
	hasMore, next = completedTaskPageMeta(0, 100, 100)
	if hasMore || next != 0 {
		t.Fatalf("exact page: hasMore=%v next=%d want false/0", hasMore, next)
	}
	hasMore, next = completedTaskPageMeta(0, 0, 0)
	if hasMore || next != 0 {
		t.Fatalf("empty page: hasMore=%v next=%d want false/0", hasMore, next)
	}
}
