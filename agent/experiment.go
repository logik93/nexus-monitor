package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type reading struct {
	USBok                                                                                                                    int
	ElapsedMs                                                                                                                int64
	Connected                                                                                                                bool
	Sent, Failed, UDPok, UDPmiss, Recovered, Pings, ESPmiss, GatewayPings, GatewayMiss, BothMiss, EspOnly, PingMs, GatewayMs int
	UDPms, HTTPms, Age                                                                                                       int64
}
type experiment struct {
	StartReply     string
	BarsOnly       bool
	Started, Ended time.Time
	Begin, End     Status
	Series         []reading
	ESP32          string
	Health         string
}

var record experiment
var recording bool
var nextRead time.Time
var phases = []string{"Paski", "Wykresy", "Paski bez SPI", "Paski z modem sleep", "Powtórka pasków"}

func (e *experiment) sample(now time.Time, s Status, online bool) {
	ms := now.Sub(e.Started).Milliseconds()
	if n := len(e.Series); n > 0 && ms-e.Series[n-1].ElapsedMs < 900 {
		return
	}
	e.Series = append(e.Series, reading{s.USBok, ms, online, s.Sent, s.Failed, s.UDPok, s.UDPmiss, s.UDPRecovered, s.Pings, s.PingFails, s.GatewaySamples, s.GatewayFails, s.BothLost, s.EspOnly, s.PingMs, s.GatewayMs, s.UDPms, s.HTTPMs, s.Age})
}
func (e *experiment) duration() int {
	if e.BarsOnly {
		return 480
	}
	return 450
}
func progressLabel(sec int) string {
	if sec >= record.duration() {
		return "Pobieranie wyniku z urządzenia"
	}
	if sec < 0 {
		sec = 0
	}
	if record.BarsOnly {
		return fmt.Sprintf("Paski   %d:%02d", (480-sec)/60, (480-sec)%60)
	}
	return fmt.Sprintf("%d/5   %s   %d:%02d", sec/90+1, phases[sec/90], (450-sec)/60, (450-sec)%60)
}

func sessionExpired(now, active time.Time, measuring bool, e experiment) bool {
	if measuring && now.Sub(e.Started) < time.Duration(e.duration()+60)*time.Second {
		return false
	}
	return now.Sub(active) > 10*time.Minute
}
func elapsedStudy(reply string, duration int) time.Duration {
	for _, part := range strings.Fields(reply) {
		if strings.HasPrefix(part, "elapsedMs=") {
			v, e := strconv.Atoi(strings.TrimPrefix(part, "elapsedMs="))
			if e == nil && v >= 0 && v < duration*1000 {
				return time.Duration(v) * time.Millisecond
			}
		}
	}
	return 0
}
func writeReport(path string, out experiment) error {
	data, e := json.MarshalIndent(out, "", "  ")
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".nexus-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
