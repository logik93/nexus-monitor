package main

import (
	"sync/atomic"
	"time"
)

// Count completed attempts, including failed sends and active USB cycles.
// An offline device must never trigger a service restart.
var cycles atomic.Uint64

type supervision struct {
	last    uint64
	changed time.Time
}

func (s *supervision) stalled(now time.Time, n uint64) bool {
	if s.changed.IsZero() || n != s.last {
		s.last = n
		s.changed = now
		return false
	}
	return now.Sub(s.changed) >= 45*time.Second
}
