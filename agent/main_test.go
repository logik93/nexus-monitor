package main

import "testing"

func TestLoad(t *testing.T) {
	prev, idle = 0, 0
	for _, s := range []struct {
		total, free uint64
		want        int
	}{{100, 40, -1}, {200, 65, 75}, {200, 65, -1}, {300, 165, 0}, {400, 165, 100}} {
		if got := load(s.total, s.free); got != s.want {
			t.Errorf("load(%d,%d) = %d, want %d", s.total, s.free, got, s.want)
		}
	}
}
func TestNumber(t *testing.T) {
	for input, want := range map[string]int{" 57.8 ": 57, "N/A": -1, "0": 0, "": -1} {
		if got := num(input); got != want {
			t.Errorf("num(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestGuests(t *testing.T) {
	s := guests([]byte(`[{"type":"qemu","name":"media","vmid":100,"status":"running"},{"type":"lxc","vmid":101,"name":"dns","status":"stopped"},{"type":"node"}]`))
	if s != ",1,1,0,1\nqemu 100 media running\nlxc 101 dns stopped\n" {
		t.Fatal(s)
	}
}
func TestTemperature(t *testing.T) {
	s := sensor{Children: []sensor{{Text: "CPU Package", SensorId: "/intelcpu/0/temperature/0", Value: "64,7 °C"}}}
	if s.temperature() != 65 {
		t.Fatal(s.temperature())
	}
}
