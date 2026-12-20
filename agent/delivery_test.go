//go:build linux

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryAndSlowSensor(t *testing.T) {
	var received int32
	ready := make(chan bool, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "win" || r.Header.Get("X-Key") != "test-key" || len(strings.Split(r.Header.Get("X-Diag"), ",")) != 9 {
			t.Error("telemetry headers")
		}
		if atomic.AddInt32(&received, 1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("X-Rate", "500")
		w.Write([]byte("ok"))
		select {
		case ready <- true:
		default:
		}
	}))
	defer server.Close()
	dir := t.TempDir()
	t.Setenv("CREDENTIALS_DIRECTORY", dir)
	if e := os.WriteFile(dir+"/nexus.conf", []byte(strings.TrimPrefix(server.URL, "http://")+" test-key win"), 0600); e != nil {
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
