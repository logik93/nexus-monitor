package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

func num(s string) int {
	n, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if e != nil {
		return -1
	}
	return int(n)
}

var client = &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func run(stop chan struct{}) {
	p, _ := os.Executable()
	if dir := os.Getenv("CREDENTIALS_DIRECTORY"); dir != "" {
		p = filepath.Join(dir, "nexus")
	}
	b, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "nexus.conf"))
	c := strings.Fields(string(b))
	if len(c) != 3 || !(c[2] == "win" || c[2] == "pve" || c[2] == "vm") {
		log.Print("config error")
		return
	}
	ctxTemp, stopTemp := context.WithCancel(context.Background())
	defer stopTemp()
	if c[2] == "win" {
		go pollTemp(ctxTemp)
	}
	rate := time.Second
	for {
		start := time.Now()
		cpu, ram, temp, total := -1, -1, -1, -1
		if c[2] != "vm" {
			cpu, ram, temp, total = stats()
			if c[2] == "win" {
				temp = int(atomic.LoadInt32(&packageC))
			}
		}
		v := []int{-1, -1, -1, -1, -1}
		if c[2] != "pve" {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			out, err := exec.CommandContext(ctx, smi, "--query-gpu=utilization.gpu,temperature.gpu,memory.used,memory.total,power.draw", "--format=csv,noheader,nounits", "-i", "0").Output()
			cancel()
			if err == nil {
				for i, s := range strings.Split(string(out), ",") {
					if i < len(v) {
						v[i] = num(s)
					}
				}
			}
		}
		data := fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d", cpu, ram, temp, v[0], v[1], v[2], v[3], v[4], total)
		if c[2] == "pve" {
			data += pveExtra()
		}
		r, err := http.NewRequest("POST", "http://"+c[0]+"/push?id="+c[2], strings.NewReader(data))
		if err != nil {
			return
		}
		r.Header.Set("X-Key", c[1])
		r.Header.Set("Content-Type", "text/plain")
		resp, e := client.Do(r)
		if e != nil {
			log.Print(e)
		} else {
			if n := num(resp.Header.Get("X-Rate")); n >= 500 && n <= 2000 {
				rate = time.Duration(n) * time.Millisecond
			}
			resp.Body.Close()
			if resp.StatusCode != 200 {
				log.Print(resp.Status)
			}
		}
		select {
		case <-stop:
			return
		case <-time.After(rate - time.Since(start)):
		}
	}
}

var prev, idle uint64

func load(t, i uint64) int {
	a, b := t-prev, i-idle
	first := prev == 0
	prev, idle = t, i
	if first || a == 0 || b > a {
		return -1
	}
	return int(100 * (a - b) / a)
}
