package main

import (
	"crypto/hmac"
	"crypto/rand"
	"encoding/hex"
	"net"
	"time"
)

// A fresh challenge binds the signed ticket to this request. A pending
// ticket only becomes active when the ESP receives a signed measurement.
func (d *datagram) discover(addr, key string) bool {
	if time.Now().Before(d.helloAt) {
		return false
	}
	d.helloAt = time.Now().Add(4 * time.Second)
	conn, e := net.DialTimeout("udp4", addr, 200*time.Millisecond)
	if e != nil {
		return false
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(500 * time.Millisecond))
	b := make([]byte, 20, 52)
	copy(b, "NX7?")
	if _, e = rand.Read(b[4:]); e != nil {
		return false
	}
	if _, e = conn.Write(append(b, mac(key, b)...)); e != nil {
		return false
	}
	var r [61]byte
	n, e := conn.Read(r[:])
	if e != nil || n != 60 || string(r[:3]) != "NX7" || (r[3] != '!' && r[3] != '-') || !hmac.Equal(r[4:20], b[4:]) || !hmac.Equal(r[28:60], mac(key, r[:28])) {
		return false
	}
	d.offer(hex.EncodeToString(r[20:28]))
	d.quiet = r[3] == '-'
	return true
}
