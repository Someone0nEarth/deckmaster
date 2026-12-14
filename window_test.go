package main

import "testing"

func TestMoveWindowSelection(t *testing.T) {
	tests := []struct {
		selection, delta, count int
		want                    int
	}{
		{1, 1, 4, 2},
		{2, 1, 4, 3},
		{3, 1, 4, 1},  // wraps around, skipping the active window
		{1, -1, 4, 3}, // and backwards
		{3, -1, 4, 2},
		{1, 1, 2, 1}, // only one other window
		{1, 1, 1, 1}, // only the active window
		{1, -1, 0, 1},
		{9, 1, 4, 1}, // selection beyond the list
	}
	for _, tt := range tests {
		if got := moveWindowSelection(tt.selection, tt.delta, tt.count); got != tt.want {
			t.Errorf("selection %d, delta %d, %d windows: got %d, want %d",
				tt.selection, tt.delta, tt.count, got, tt.want)
		}
	}
}

func TestClampWindowSelection(t *testing.T) {
	tests := []struct{ selection, count, want int }{
		{1, 3, 1}, {2, 3, 2}, {3, 3, 2}, {0, 3, 1}, {5, 0, 1}, {1, 1, 1},
	}
	for _, tt := range tests {
		if got := clampWindowSelection(tt.selection, tt.count); got != tt.want {
			t.Errorf("selection %d, %d windows: got %d, want %d", tt.selection, tt.count, got, tt.want)
		}
	}
}
