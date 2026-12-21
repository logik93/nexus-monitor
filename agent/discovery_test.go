package main

import (
	"crypto/hmac"
	"encoding/binary"
	"net"
	"testing"
	"time"
)

func TestOfflineSession(t *testing.T) {
	c, e := net.ListenPacket("udp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(4 * time.Second))
	const key = "demo"
	go func() {
		for i := 0; i < 5; i++ {
			var b [96]byte
			n, a, err := c.ReadFrom(b[:])
			if err != nil {
				return
			}
			if n == 52 && hmac.Equal(mac(key, b[:20]), b[20:n]) {
				b[3] = '-'
				copy(b[20:28], "12345678")
				if i == 0 {
					b[4] ^= 1
				}
				tag := mac(key, b[:28])
				if i == 1 {
					tag[0] ^= 1
				}
				c.WriteTo(append(b[:28], tag...), a)
			} else if n == 80 && string(b[:8]) == "12345678" && hmac.Equal(mac(key, b[:48]), b[48:n]) {
				v := uint32(500)
				if i == 3 {
					v |= 1 << 31
				}
				binary.LittleEndian.PutUint32(b[12:], v)
				c.WriteTo(append(b[:16], mac(key, b[:16])...), a)
			}
		}
	}()
	addr := c.LocalAddr().String()
	var d datagram
	defer d.close()
	for i := 0; i < 3; i++ {
		d.helloAt = time.Time{}
		if d.discover(addr, key) != (i == 2) {
			t.Fatal(i)
		}
	}
	if !d.quiet {
		t.Fatal("offline")
	}
	for _, q := range []bool{true, false} {
		if d.exchange(addr, key, "26,3128,-1,17,50,45,8192,31,32768") != 500 || d.quiet != q {
			t.Fatal("ack flag")
		}
	}
}
func TestWebControls(t *testing.T) {
	tab = 3
	admin()
	if at(600, 550) != "webstop" || at(800, 550) != "webtest" {
		t.Fatal("buttons")
	}
}
