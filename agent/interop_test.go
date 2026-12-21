package main

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestMbedTLS(t *testing.T) {
	server := os.Getenv("WIRE_SERVER")
	if server == "" {
		t.Skip("requires compiled tests/wire.cpp")
	}
	cmd := exec.Command(server)
	p, _ := cmd.StdoutPipe()
	cmd.Stderr = os.Stderr
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	var port string
	if _, e := fmt.Fscanln(p, &port); e != nil {
		t.Fatal(e)
	}
	for _, op := range []byte{1, 2, 12, 14, 20, 21, 22, 23, 24, 25, 4, 0, 1} {
		key := "example-pass-58"
		var body []byte
		if op >= 20 {
			key = "example-key"
		}
        if op == 14 {body=[]byte("WExample-Test-Only")}
		if op == 2 {
			body = bytes.Repeat([]byte("X"), 33)
		}
		if op == 12 {
			body = bytes.Repeat([]byte("BIN"), 350000)
		}
		if op >= 21 {
			body = bytes.Repeat([]byte("a"), 1750)
		}
		if op == 4 {
			key = "wrong-key"
		}
		c, e := net.DialTimeout("tcp4", "127.0.0.1:"+port, time.Second)
		if e != nil {
			t.Fatal(e)
		}
		c.SetDeadline(time.Now().Add(10 * time.Second))
		a, e := transact58(c, key, op, body)
		c.Close()
		if op == 4 || op == 0 {
			if e == nil {
				t.Fatal("unexpected success")
			}
			continue
		}
		if op == 1 {
			body = bytes.Repeat([]byte("N"), 32000)
		}
		if op == 12 {
			body = body[:42]
		}
		if e != nil || a.code != 200 || a.rate != 750 || a.extra != "::::::::::::" || !bytes.Equal(body, a.data) {
			t.Fatal(op, e, len(a.data))
		}
	}
}
