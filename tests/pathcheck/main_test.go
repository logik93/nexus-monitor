package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPaths(t *testing.T) {
	for _, s := range []string{"OK", "OTHER_DEVICE", "HTTP_WAIT", "HTTP_BODY", "TCP_CONNECT"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch s {
			case "OK":
				fmt.Fprint(w, "NEXUS OK v5")
			case "HTTP_WAIT":
				time.Sleep(500 * time.Millisecond)
			case "HTTP_BODY":
				w.Header().Set("Content-Length", "100")
				fmt.Fprint(w, "abc")
			default:
				fmt.Fprint(w, "unknown")
			}
		}))
		if s == "TCP_CONNECT" {
			srv.Close()
		}
		a, _ := check(srv.URL, 300*time.Millisecond)
		srv.Close()
		if a != s {
			t.Fatal(s, a)
		}
	}
}
