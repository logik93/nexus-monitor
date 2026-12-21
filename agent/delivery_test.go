//go:build linux

package main

import (
	"context"

	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryAndSlowSensor(t *testing.T) {
	var received int32
	ready := make(chan bool, 1)
	old := metricExchange
	defer func() { metricExchange = old }()
	metricExchange = func(ctx context.Context, ip, key string, op byte, data []byte) (answer58, error) {
		if ip != "192.168.1.103" || key != "test-key" || op != 21 || len(strings.Split(string(data), ",")) != 9 {
			t.Error("telemetry")
		}
		if atomic.AddInt32(&received, 1) == 1 {
			return answer58{code: 503}, nil
		}
		select {
		case ready <- true:
		default:
		}
		return answer58{rate: 500, code: 200}, nil
	}
	dir := t.TempDir()
	t.Setenv("CREDENTIALS_DIRECTORY", dir)
	if e := os.WriteFile(dir+"/nexus.conf", []byte("192.168.1.103 test-key win"), 0600); e != nil {
		t.Fatal(e)
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { run(stop); close(done) }()
	select {
	case <-ready:
	case <-time.After(3 * time.Second):
		t.Error("no retry")
	}
	time.Sleep(90 * time.Millisecond)
	close(stop)
	<-done
	v := snapshot()
	if v.Failed != 1 || v.Retries != 1 || v.Sent < 1 || v.Code != 200 {
		t.Fatal(v)
	}
}
