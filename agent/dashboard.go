package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"
)

//go:embed dashboard.html
var html string

const local = "127.0.0.1:49752"

func dashboard(ctx context.Context, ip string) {
	if a := net.ParseIP(ip); a.To4() == nil || !a.IsPrivate() {
		return
	}
	content := strings.ReplaceAll(html, "ESP_ADDRESS", ip)
	srv := &http.Server{Addr: local, ReadHeaderTimeout: 2 * time.Second, WriteTimeout: 3 * time.Second, IdleTimeout: 10 * time.Second}
	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != local || r.Method != "GET" {
			http.Error(w, "Forbidden", 403)
			return
		}
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(content))
		case "/data":
			if r.Header.Get("X-Nexus") != "1" {
				http.Error(w, "Forbidden", 403)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(snapshot())
		default:
			http.NotFound(w, r)
		}
	})
	go func() { <-ctx.Done(); srv.Close() }()
	if err := srv.ListenAndServe(); ctx.Err() == nil && err != nil {
		mu.Lock()
		event("Panel lokalny • port 49752 zajęty")
		mu.Unlock()
	}
}
