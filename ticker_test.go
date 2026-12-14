package main

import (
	"testing"
	"time"
)

func TestTickerOffset(t *testing.T) {
	// 60 pixels too wide: 2 seconds to scroll each way
	tests := []struct {
		elapsed time.Duration
		want    int
	}{
		{0, 0},
		{tickerPause - time.Millisecond, 0},
		{tickerPause + time.Second, 30},
		{tickerPause + 2*time.Second, 60},
		{2*tickerPause + 2*time.Second - time.Millisecond, 60},
		{2*tickerPause + 3*time.Second, 30},
		{2*tickerPause + 4*time.Second, 0},        // next cycle starts
		{3*tickerPause + 5*time.Second, 30},       // second cycle
		{10*(2*tickerPause+4*time.Second) + 0, 0}, // many cycles later
	}
	for _, tt := range tests {
		if got := tickerOffset(60, tt.elapsed); got != tt.want {
			t.Errorf("after %s: got %d, want %d", tt.elapsed, got, tt.want)
		}
	}

	if got := tickerOffset(0, time.Hour); got != 0 {
		t.Errorf("fitting text: got %d, want 0", got)
	}
	if got := tickerOffset(-10, time.Hour); got != 0 {
		t.Errorf("fitting text: got %d, want 0", got)
	}
}
