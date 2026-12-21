//go:build linux

package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestFallbackHTTP(t *testing.T) {
	if os.Getenv("TEST_FALLBACK") != "1" {
		t.Skip("requires isolated loopback port 80")
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	old := client.Transport
	defer func() { client.Transport = old }()
	client.Transport = &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "tcp4", ln.Addr().String())
	}}
	var count int32
	received := make(chan bool, 1)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&count, 1) == 1 {
			w.Header().Set("X-UDP", "0123456789abcdef")
		} else {
			select {
			case received <- r.Header.Get("X-UDP") == "1":
			default:
			}
		}
		w.Header().Set("X-Rate", "500")
		w.Write([]byte("ok"))
	})}
	go srv.Serve(ln)
	defer srv.Close()
	dir := t.TempDir()
	t.Setenv("CREDENTIALS_DIRECTORY", dir)
	if e := os.WriteFile(dir+"/nexus.conf", []byte("127.0.0.1 example-key win"), 0600); e != nil {
		t.Fatal(e)
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() { run(stop); close(done) }()
	select {
	case ok := <-received:
		if !ok {
			t.Error("no immediate renegotiation")
		}
	case <-time.After(4 * time.Second):
		t.Error("fallback missing")
	}
	time.Sleep(80 * time.Millisecond)
	close(stop)
	<-done
	v := snapshot()
	if v.UDPmiss != 2 || v.Transport != "HTTP" || v.Sent != 2 {
		t.Fatal(v)
	}
}
