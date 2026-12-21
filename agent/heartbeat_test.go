package main

import (
	"testing"
	"time"
)

func TestSupervision(t *testing.T) {
	var s supervision
	now := time.Unix(100, 0)
	for i := 0; i < 100; i++ {
		if s.stalled(now, uint64(i)) {
			t.Fatal("normal attempts")
		}
		now = now.Add(5 * time.Second)
	}
	if s.stalled(now.Add(39*time.Second), 99) || !s.stalled(now.Add(40*time.Second), 99) {
		t.Fatal("stall threshold")
	}
	if s.stalled(now.Add(12*time.Hour), 100) {
		t.Fatal("progress after sleep")
	}
}
