package main

import (
	"context"
	"testing"
)

func TestNativeFallback(t *testing.T) {
	old := metricExchange
	defer func() { metricExchange = old }()
	metricExchange = func(_ context.Context, ip, key string, op byte, b []byte) (answer58, error) {
		if op < 21 || op > 23 || string(b) != "sample" {
			t.Fatal(op)
		}
		return answer58{code: 200, rate: 750}, nil
	}
	for _, host := range []string{"win", "pve", "vm"} {
		n, code := post(context.Background(), []string{"192.168.1.103", "example-key", host}, "sample", &datagram{})
		if code != 200 || n != 750 || snapshot().Transport != "TCP" {
			t.Fatal(host)
		}
	}
}
