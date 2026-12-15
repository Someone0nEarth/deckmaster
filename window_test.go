package main

import "testing"

func TestMoveWindowSelection_WrapsAroundSkippingTheActiveWindow(t *testing.T) {
	windowCount := 4 // the active window and three others

	moves := []struct {
		name      string
		selection int
		delta     int
		moved     int
	}{
		{"forward", 1, 1, 2},
		{"forward from the last", 3, 1, 1},
		{"backward from the first", 1, -1, 3},
		{"backward", 3, -1, 2},
		{"from beyond the list", 9, 1, 1},
	}
	for _, move := range moves {
		t.Run(move.name, func(t *testing.T) {
			if moved := moveWindowSelection(move.selection, move.delta, windowCount); moved != move.moved {
				t.Errorf("got %d", moved)
			}
		})
	}
}

func TestMoveWindowSelection_StaysWithoutOtherWindows(t *testing.T) {
	for _, windowCount := range []int{0, 1, 2} {
		if moved := moveWindowSelection(previousWindow, 1, windowCount); moved != previousWindow {
			t.Errorf("%d windows: got %d", windowCount, moved)
		}
	}
}

func TestClampWindowSelection_KeepsSelectionWithinTheOtherWindows(t *testing.T) {
	windowCount := 3

	selections := []struct {
		name      string
		selection int
		clamped   int
	}{
		{"within", 2, 2},
		{"beyond the last", 3, 2},
		{"the active window", 0, 1},
	}
	for _, selection := range selections {
		t.Run(selection.name, func(t *testing.T) {
			if clamped := clampWindowSelection(selection.selection, windowCount); clamped != selection.clamped {
				t.Errorf("got %d", clamped)
			}
		})
	}
}
