package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const smi = "/usr/bin/nvidia-smi"

func read(p string) string { b, _ := os.ReadFile(p); return strings.TrimSpace(string(b)) }
func stats() (int, int, int, int) {
	var v [8]uint64
	var t uint64
	fmt.Sscan(read("/proc/stat"), new(string), &v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7])
	for _, x := range v {
		t += x
	}
	var total, avail int
	for _, l := range strings.Split(read("/proc/meminfo"), "\n") {
		fmt.Sscanf(l, "MemTotal: %d", &total)
		fmt.Sscanf(l, "MemAvailable: %d", &avail)
	}
	ram, temp := -1, -1
	if total > 0 && avail > 0 {
		ram = (total - avail) / 1024
	}
	paths, _ := filepath.Glob("/sys/class/hwmon/hwmon*")
	for _, p := range paths {
		if read(p+"/name") == "k10temp" {
			if n := num(read(p + "/temp1_input")); n > 0 {
				temp = n / 1000
			}
		}
	}
	return load(t, v[3]+v[4]), ram, temp, total / 1024
}
func main() { run(make(chan struct{})) }

func windowsPoll(context.Context)       {}
func dashboard(context.Context, string) {}

func quiet(*exec.Cmd)                   {}
func probeLoop(context.Context, string) {}
func cableLoop(context.Context, string) {}
func localTemperature() int             { return -1 }
