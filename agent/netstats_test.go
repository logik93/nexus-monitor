package main

import (
	"testing"
	"time"
)

func TestNIC(t *testing.T) {
	a := sampleNIC{counters{20, 30, 1, 1}, 2, time.Now()}
	b := sampleNIC{counters{250020, 500030, 5, 4}, 2, a.at.Add(2 * time.Second)}
	if d, u := b.speed(a); d != 125000 || u != 250000 {
		t.Fatal(d, u)
	}
	a.rx = b.rx + 1
	if d, u := b.speed(a); d+u != 0 {
		t.Fatal("counter reset")
	}
	a.rx = 0
	a.index++
	if d, u := b.speed(a); d+u != 0 {
		t.Fatal("changed NIC")
	}
}
