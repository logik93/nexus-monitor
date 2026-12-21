package main

import (
	"context"
	"fmt"

	"log"
	"net"

	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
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

var metricExchange = exchange58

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
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	if c[2] == "win" {
		go pollTemp(ctx)
		if runtime.GOOS == "windows" {
			mu.Lock()
			event("Start usługi NEXUS 6.1.0")
			mu.Unlock()
			go dashboard(ctx, c[0])
			go probeLoop(ctx, c[0])
			go cableLoop(ctx, c[1])
		}
		go windowsPoll(ctx)
		go gpuPoll(ctx)
	}
	if c[2] != "vm" {
		go networkPoll(ctx, c)
	}
	if c[2] == "vm" {
		go gpuPoll(ctx)
	}
	var udp datagram
	defer udp.close()
	rate := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		cycles.Add(1)
		if c[2] == "win" && usbActive() {
			pause(ctx, 150*time.Millisecond)
			continue
		}
		data := ""
		if c[2] != "win" {
			cpu, ram, temp, total := -1, -1, -1, -1
			if c[2] == "pve" {
				cpu, ram, temp, total = stats()
			}
			v := snapshot()
			data = fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d", cpu, ram, temp, v.GPU, v.GTemp, v.Used, v.VRAM, v.Power, total)
			if c[2] == "pve" {
				data += pveExtra()
			}
		}
		for attempt := 0; attempt < 2; attempt++ {
			if ctx.Err() != nil {
				return
			}
			if c[2] == "win" {
				if usbActive() {
					break
				}
				data = payload()
			}
			if attempt == 0 && c[2] == "win" {
				addr := net.JoinHostPort(c[0], "49753")
				if udp.ready(time.Now()) || udp.discover(addr, c[1]) {
					if n := udp.try(c, data); n > 0 {
						rate = time.Duration(n) * time.Millisecond
						break
					}
					data = payload()
				}

			}
			n, code := post(ctx, c, data, &udp)
			if code == 200 {
				if n >= 500 && n <= 2000 {
					rate = time.Duration(n) * time.Millisecond
				}
				break
			}
			if code >= 400 && code < 500 {
				udp.offer("")
				break
			}
			if attempt == 0 {
				if !pause(ctx, 180*time.Millisecond) {
					return
				}
				mu.Lock()
				state.Retries++
				mu.Unlock()
			}
		}
		if !pause(ctx, rate-time.Since(start)) {
			return
		}
	}
}

type Status struct {
	USBPort, USBStatus                                                       string
	USBok                                                                    int
	Agent                                                                    string
	Gateway                                                                  string
	GatewayMs, GatewayFails, GatewaySamples, BothLost, EspOnly, UDPRecovered int
	Recent                                                                   []string
	Transport                                                                string
	UDPms                                                                    int64
	UDPok, UDPmiss, Pings, PingFails, PingMs                                 int
	PingLost                                                                 bool
	CPU, RAM, Total, Temp, GPU, GTemp, Used, VRAM, Power                     int
	GPUMs, CPUMs, RAMMs, TCPMs, MaxMs, Age                                   int64
	Sent, Failed, Retries, Code                                              int
	Events                                                                   []string
}

var state = Status{Agent: "6.1.0", CPU: -1, RAM: -1, Total: -1, GPU: -1, GTemp: -1, Used: -1, VRAM: -1, Power: -1}
var mu sync.Mutex
var success, cpuAt, ramAt, gpuAt time.Time

func snapshot() Status {
	mu.Lock()
	defer mu.Unlock()
	v := state
	v.Temp = int(atomic.LoadInt32(&packageC))
	v.Recent = append([]string{}, state.Recent...)
	v.Events = append([]string{}, state.Events...)
	v.Age = -1
	if !success.IsZero() {
		v.Age = time.Since(success).Milliseconds()
	}
	if time.Since(cpuAt) > 3*time.Second {
		v.CPU = -1
	}
	if time.Since(ramAt) > 3*time.Second {
		v.RAM = -1
		v.Total = -1
	}
	if time.Since(gpuAt) > 5*time.Second {
		v.GPU = -1
		v.GTemp = -1
		v.Used = -1
		v.VRAM = -1
		v.Power = -1
	}
	return v
}
func payload() string {
	v := snapshot()
	return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d", v.CPU, v.RAM, v.Temp, v.GPU, v.GTemp, v.Used, v.VRAM, v.Power, v.Total)
}
func event(s string) {
	state.Events = append([]string{time.Now().Format("15:04:05") + "  " + s}, state.Events...)
	if len(state.Events) > 32 {
		state.Events = state.Events[:32]
	}
}
func pause(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
func post(ctx context.Context, c []string, data string, udp *datagram) (int, int) {
	t := time.Now()
	op := map[string]byte{"win": 21, "pve": 22, "vm": 23}[c[2]]
	res, e := metricExchange(ctx, c[0], c[1], op, []byte(data))
	n, code := 0, 0
	if e == nil {
		n, code = res.rate, res.code
	}
	mu.Lock()
	defer mu.Unlock()
	state.Transport = "TCP"
	state.TCPMs = time.Since(t).Milliseconds()
	if state.TCPMs > state.MaxMs {
		state.MaxMs = state.TCPMs
	}
	if code == 200 {
		if state.Code != 200 {
			event("ESP32 • połączono")
		}
		state.Sent++
		success = time.Now()
	} else {
		state.Failed++
		desc := fmt.Sprintf("TCP %d", code)
		if code == 0 {
			desc = "brak odpowiedzi / błąd sieci"
		}
		event(fmt.Sprintf("%s • %d ms", desc, state.TCPMs))
	}
	state.Code = code
	return n, code
}
func gpuPoll(ctx context.Context) {
	for ctx.Err() == nil {
		start := time.Now()
		deadline, stop := context.WithTimeout(ctx, 1500*time.Millisecond)
		cmd := exec.CommandContext(deadline, smi, "--query-gpu=utilization.gpu,temperature.gpu,memory.used,memory.total,power.draw", "--format=csv,noheader,nounits", "-i", "0")
		quiet(cmd)
		out, err := cmd.Output()
		stop()
		v := [5]int{-1, -1, -1, -1, -1}
		if err == nil {
			for i, s := range strings.Split(string(out), ",") {
				if i < len(v) {
					v[i] = num(s)
				}
			}
		}
		mu.Lock()
		if v[0] < 0 && (state.GPU >= 0 || gpuAt.IsZero()) {
			event("GPU • brak danych nvidia-smi")
		}
		state.GPU, state.GTemp, state.Used, state.VRAM, state.Power = v[0], v[1], v[2], v[3], v[4]
		gpuAt = time.Now()
		state.GPUMs = time.Since(start).Milliseconds()
		mu.Unlock()
		if !pause(ctx, 500*time.Millisecond-time.Since(start)) {
			return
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
