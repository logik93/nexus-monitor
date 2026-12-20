package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"net"
	"strconv"
	"strings"
	"time"
)

type datagram struct {
	token []byte
	seq   uint32
	next  time.Time
}

func mac(key string, b []byte) []byte {
	h := hmac.New(sha256.New, []byte(key))
	h.Write(b)
	return h.Sum(nil)
}
func (d *datagram) offer(s string) {
	d.token = nil
	if len(s) != 16 {
		return
	}
	if b, e := hex.DecodeString(s); e == nil {
		d.token = b
		d.seq = 0
	}
}
func (d *datagram) exchange(addr, key, payload string) int {
	conn, e := net.DialTimeout("udp4", addr, 200*time.Millisecond)
	if e != nil {
		return 0
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(450 * time.Millisecond))
	b := make([]byte, 48, 80)
	copy(b, d.token)
	d.seq++
	binary.LittleEndian.PutUint32(b[8:], d.seq)
	fields := strings.Split(payload, ",")
	if len(fields) != 9 {
		return 0
	}
	for i, s := range fields {
		n, e := strconv.ParseInt(s, 10, 32)
		if e != nil {
			return 0
		}
		binary.LittleEndian.PutUint32(b[12+i*4:], uint32(n))
	}
	b = append(b, mac(key, b)...)
	if _, e = conn.Write(b); e != nil {
		return 0
	}
	var ack [49]byte
	n, e := conn.Read(ack[:])
	if e != nil || n != 48 || !bytes.Equal(b[:12], ack[:12]) || !hmac.Equal(mac(key, ack[:16]), ack[16:48]) {
		return 0
	}
	rate := int(binary.LittleEndian.Uint32(ack[12:]))
	if rate < 500 || rate > 2000 {
		return 0
	}
	return rate
}
func (d *datagram) try(c []string, body string) int {
	if len(d.token) != 8 {
		return 0
	}
	start := time.Now()
	n := d.exchange(net.JoinHostPort(c[0], "49753"), c[1], body)
	mu.Lock()
	defer mu.Unlock()
	state.UDPms = time.Since(start).Milliseconds()
	if n == 0 {
		state.UDPmiss++
		state.Retries++
		state.Failed++
		state.Code = 0
		d.token = nil
		d.next = time.Now().Add(10 * time.Second)
		event("UDP • brak potwierdzenia, przejście na HTTP")
	} else {
		if state.Transport != "UDP" {
			event("UDP • potwierdzono odbiór")
		}
		state.Transport = "UDP"
		state.UDPok++
		state.Code = 200
		state.Sent++
		success = time.Now()
	}
	return n
}
