package main

import (
	"context"
	"math"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func readNIC(n *net.Interface) (counters, error) {
	var vals [4]uint64
	for i, key := range []string{"rx_bytes", "tx_bytes", "rx_packets", "tx_packets"} {
		b, e := os.ReadFile("/sys/class/net/" + n.Name + "/statistics/" + key)
		if e != nil {
			return counters{}, e
		}
		vals[i], e = strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
		if e != nil {
			return counters{}, e
		}
	}
	return counters{vals[0], vals[1], vals[2], vals[3]}, nil
}
func networkPing(parent context.Context, ip string) int {
	if net.ParseIP(ip) == nil {
		return -1
	}
	ctx, cancel := context.WithTimeout(parent, 1300*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ping", "-n", "-c", "1", "-W", "1", ip)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	b, e := cmd.Output()
	if e != nil {
		return -1
	}
	for _, f := range strings.Fields(string(b)) {
		if strings.HasPrefix(f, "time=") {
			if ms, e := strconv.ParseFloat(f[5:], 64); e == nil {
				return int(math.Round(ms))
			}
		}
	}
	return -1
}
