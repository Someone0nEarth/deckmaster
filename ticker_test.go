package main

import (
	"testing"
	"time"
)

func TestTickerMotion_ScrollsBackAndForth(t *testing.T) {
	motion := tickerMotion{pixelsPerSecond: 30, pause: time.Second}
	overflow := 60 // two seconds to scroll each way

	steps := []struct {
		name    string
		elapsed time.Duration
		offset  int
	}{
		{"rests at the start", 999 * time.Millisecond, 0},
		{"half way to the end", 2 * time.Second, 30},
		{"reaches the end", 3 * time.Second, 60},
		{"rests at the end", 3999 * time.Millisecond, 60},
		{"half way back", 5 * time.Second, 30},
		{"starts over", 6 * time.Second, 0},
		{"second round", 8 * time.Second, 30},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			if offset := motion.offset(overflow, step.elapsed); offset != step.offset {
				t.Errorf("got %d, want %d", offset, step.offset)
			}
		})
	}
}

func TestTickerMotion_FittingTextStaysPut(t *testing.T) {
	motion := tickerMotion{pixelsPerSecond: 30, pause: time.Second}

	for _, overflow := range []int{0, -10} {
		if offset := motion.offset(overflow, time.Hour); offset != 0 {
			t.Errorf("overflow %d: got %d", overflow, offset)
		}
	}
}
