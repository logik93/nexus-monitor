package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRecordingLifetime(t *testing.T) {
	if responseError(403) == unauthorized || responseError(401) != unauthorized {
		t.Fatal("auth")
	}
	now := time.Now()
	stale := now.Add(-11 * time.Minute)
	for _, bars := range []bool{false, true} {
		e := experiment{Started: now, BarsOnly: bars}
		file := filepath.Join(t.TempDir(), "partial.json")
		for i := 0; i <= e.duration(); i++ {
			ts := now.Add(time.Duration(i) * time.Second)
			if sessionExpired(ts, stale, true, e) {
				t.Fatal("lost session", i)
			}
			e.sample(ts, Status{USBok: i}, true)
			if i%30 == 0 {
				if err := writeReport(file, e); err != nil {
					t.Fatal(err)
				}
			}
		}
		var saved experiment
		b, err := os.ReadFile(file)
		if err != nil || json.Unmarshal(b, &saved) != nil || len(saved.Series) != e.duration()+1 {
			t.Fatal("checkpoint lost")
		}
		if !sessionExpired(now, stale, false, e) || !sessionExpired(now.Add(11*time.Minute), stale, true, e) {
			t.Fatal("indefinite login")
		}
	}
	if elapsedStudy("running test=bars480 phase=0 elapsedMs=65000", 480) != 65*time.Second {
		t.Fatal("resume")
	}
}
func TestUSBProtocol(t *testing.T) {
	t0 := time.Now()
	var s cableSession
	read := func() string { return "1,2,-1,4,5,6,7,8,9" }
	for _, line := range []string{"NEXUS READY", "", signedLine("other", "NX5? 0123456789abcdef"), "up=100", signedLine("demo", "NX5+ 0123456789abcdef")} {
		if b, ok := s.onLine(line, "demo", t0, read); b != "" || ok {
			t.Fatal("unexpected response")
		}
	}
	b, ok := s.onLine(signedLine("demo", "NX5? 0123456789abcdef"), "demo", t0, read)
	if b != signedLine("demo", "NX5! 0123456789abcdef "+read()) || ok {
		t.Fatal("request")
	}
	ack := signedLine("demo", "NX5+ 0123456789abcdef")
	if _, ok = s.onLine(ack, "demo", t0, read); !ok {
		t.Fatal("ack")
	}
	if _, ok = s.onLine(ack, "demo", t0, read); ok {
		t.Fatal("duplicate ack")
	}
}
func TestBoardUSB(t *testing.T) {
	bin := os.Getenv("BOARD_SIM")
	if bin == "" {
		t.Skip("requires native simulator")
	}
	c := exec.Command(bin)
	stdout, e := c.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	in, e := c.StdinPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = c.Start(); e != nil {
		t.Fatal(e)
	}
	defer c.Process.Kill()
	rd := bufio.NewScanner(stdout)
	var s cableSession
	for i := 1; i <= 1000; i++ {
		read := func() string { return fmt.Sprintf("%d,3136,-1,4,56,1012,8192,78,32768", i%100) }
		if !rd.Scan() {
			t.Fatal("poll", i)
		}
		reply, ack := s.onLine(rd.Text(), "demo", time.Now(), read)
		if ack || reply == "" {
			t.Fatal("request", i)
		}
		if _, e := in.Write([]byte(reply)); e != nil {
			t.Fatal(e)
		}
		if !rd.Scan() {
			t.Fatal("acceptance", i)
		}
		if _, ok := s.onLine(rd.Text(), "demo", time.Now(), read); !ok {
			t.Fatal("ack", i)
		}
	}
	if e = c.Wait(); e != nil {
		t.Fatal(e)
	}
}
