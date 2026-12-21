package main

import (
	"os"
	"testing"
	"time"
)

func TestUDPRecovery(t *testing.T) {
	if os.Getenv("TEST_UDP") != "1" {
		t.Skip("requires local ESP32 receiver simulator")
	}
	d := datagram{}
	d.offer("0001020304050607")
	addr := "127.0.0.1:49753"
	body := "26,3128,-1,17,50,45,8192,31,32768"
	if d.exchange(addr, "test-key", body) != 750 {
		t.Fatal("first ACK")
	}
	d.seq = 0
	if d.exchange(addr, "test-key", body) != 0 {
		t.Fatal("duplicate accepted")
	}
	if d.exchange(addr, "wrong-key", body) != 0 {
		t.Fatal("invalid tag accepted")
	}
	d.seq = 1
	if d.exchange(addr, "test-key", body) != 750 {
		t.Fatal("next ACK")
	}
	if d.try([]string{"127.0.0.1", "test-key"}, body) != 0 || d.ready(time.Now()) || !d.next.IsZero() {
		t.Fatal("fallback")
	}
	d.offer("0001020304050607")
	if d.try([]string{"127.0.0.1", "test-key"}, body) != 0 || time.Until(d.next) < 9*time.Second {
		t.Fatal("no backoff")
	}
}
func TestRadioView(t *testing.T) {
	if !setRadio("211 1\nAP\nPHY\nUDP\nTEST") || !radioTest || radioCfg[0] != 2 {
		t.Fatal("config")
	}
	tab = 3
	admin()
	if at(67, 558) != "confirmRadio" {
		t.Fatal("no confirm")
	}
	if setRadio("392 1") {
		t.Fatal("invalid accepted")
	}
}
func TestPower(t *testing.T) {
	for i := 0; i <= 9; i++ {
		if !setRadio("1"+string(rune(48+i))+"1 0") || radioCfg[1] != i {
			t.Fatal(i)
		}
		tab = 3
		admin()
		if at(280, 145) != "faults" {
			t.Fatal("history")
		}
	}
	if setRadio("1:1 0") {
		t.Fatal("invalid")
	}
}
func TestProbeAfterHttpTimeout(t *testing.T) {
	var d datagram
	t0 := time.Now()
	d.offer("0001020304050607")
	d.seq = 42
	d.deferProbe(t0)
	if d.ready(t0) || !d.ready(t0.Add(5*time.Second)) || d.seq != 42 {
		t.Fatal("probe")
	}
	d.deferProbe(t0.Add(time.Minute))
	if d.ready(t0.Add(90 * time.Second)) {
		t.Fatal("stale")
	}
	d.offer("0001020304050607")
	if !d.ready(t0) || d.seq != 0 {
		t.Fatal("renewal")
	}
	d.offer("")
	if d.ready(t0) {
		t.Fatal("disabled")
	}
}
