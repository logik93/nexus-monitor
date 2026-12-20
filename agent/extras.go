package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

type sensor struct {
	Text, SensorId, Value string
	Children              []sensor
}

func (s sensor) temperature() int {
	if strings.EqualFold(s.Text, "CPU Package") && (s.SensorId == "" || strings.Contains(strings.ToLower(s.SensorId), "cpu")) {
		f := strings.Fields(strings.ReplaceAll(s.Value, ",", "."))
		if len(f) > 0 {
			v, e := strconv.ParseFloat(strings.TrimRight(f[0], "°CF"), 64)
			if strings.Contains(s.Value, "F") {
				v = (v - 32) * 5 / 9
			}
			if e == nil && v > 0 && v < 130 {
				return int(v + 0.5)
			}
		}
	}
	for _, c := range s.Children {
		if n := c.temperature(); n >= 0 {
			return n
		}
	}
	return -1
}

var packageC int32 = -1

func pollTemp(ctx context.Context) {
	local := http.Client{Timeout: 1200 * time.Millisecond, Transport: &http.Transport{}, CheckRedirect: client.CheckRedirect}
	for ctx.Err() == nil {
		v := -1
		r, _ := http.NewRequestWithContext(ctx, "GET", "http://127.0.0.1:8085/data.json", nil)
		res, e := local.Do(r)
		if e == nil {
			var root sensor
			if res.StatusCode == 200 && json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&root) == nil {
				v = root.temperature()
			}
			res.Body.Close()
		}
		old := atomic.SwapInt32(&packageC, int32(v))
		if old < 0 && v >= 0 || old >= 0 && v < 0 {
			mu.Lock()
			if v < 0 {
				event("CPU • brak temperatury LHM")
			} else {
				event("CPU • odczyt temperatury aktywny")
			}
			mu.Unlock()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

type guest struct {
	Type, Name, Status string
	VMID               int
}

var clean = regexp.MustCompile("[^a-zA-Z0-9._-]")

func guests(b []byte) string {
	var rows []guest
	if json.Unmarshal(b, &rows) != nil {
		return ",-1,-1,-1,-1"
	}
	var vm, vt, lx, lt int
	var names strings.Builder
	for _, g := range rows {
		run := g.Status == "running"
		switch g.Type {
		case "qemu":
			vt++
			if run {
				vm++
			}
		case "lxc":
			lt++
			if run {
				lx++
			}
		default:
			continue
		}
		n := clean.ReplaceAllString(g.Name, "_")
		if len(n) > 24 {
			n = n[:24]
		}
		line := fmt.Sprintf("%s %d %s %s\n", g.Type, g.VMID, n, clean.ReplaceAllString(g.Status, "_"))
		if names.Len()+len(line) <= 1500 {
			names.WriteString(line)
		}
	}
	return fmt.Sprintf(",%d,%d,%d,%d\n%s", vm, vt, lx, lt, names.String())
}
func pveExtra() string {
	const path = "/run/nexus-guests/list.json"
	fi, e := os.Stat(path)
	if e != nil || time.Since(fi.ModTime()) > 45*time.Second {
		return ",-1,-1,-1,-1"
	}
	b, _ := os.ReadFile(path)
	return guests(b)
}
