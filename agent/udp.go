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
	failedRounds int
	conn         net.Conn
	address      string
	token        []byte
	seq          uint32
	next         time.Time
}

func mac(key string, b []byte) []byte {
	h := hmac.New(sha256.New, []byte(key))
	h.Write(b)
	return h.Sum(nil)
}
func (d *datagram) close() {
	if d.conn != nil {
		d.conn.Close()
		d.conn = nil
	}
}
func (d *datagram) offer(s string) {
	d.close()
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
	if d.conn == nil || addr != d.address {
		d.close()
		conn, e := net.DialTimeout("udp4", addr, 200*time.Millisecond)
		if e != nil {
			return 0
		}
		d.conn = conn
		d.address = addr
	}
	conn := d.conn
	deadline := time.Now().Add(450 * time.Millisecond)
	conn.SetDeadline(deadline)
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
	if _, e := conn.Write(b); e != nil {
		return 0
	}
	var ack [49]byte
	for time.Now().Before(deadline) {
		n, e := conn.Read(ack[:])
		if e != nil {
			d.close()
			return 0
		}
		if n != 48 || !bytes.Equal(b[:12], ack[:12]) || !hmac.Equal(mac(key, ack[:16]), ack[16:48]) {
			continue
		}
		rate := int(binary.LittleEndian.Uint32(ack[12:]))
		if rate >= 500 && rate <= 2000 {
			return rate
		}
	}
	return 0
}
func (d *datagram) try(c []string, body string) int {
	if len(d.token) != 8 {
		return 0
	}
	start := time.Now()
	addr := net.JoinHostPort(c[0], "49753")
	n := d.exchange(addr, c[1], body)
	retried := n == 0
	if retried {
		mu.Lock()
		state.UDPmiss++
		state.Retries++
		state.Failed++
		mu.Unlock()
		// Send a fresh sample with a new sequence even if the previous ACK was lost.
		n = d.exchange(addr, c[1], payload())
	}
	mu.Lock()
	defer mu.Unlock()
	state.UDPms = time.Since(start).Milliseconds()
	if n == 0 {
		state.UDPmiss++
		state.Retries++
		state.Failed++
		state.Code = 0
		d.close()
		d.token = nil
		d.failedRounds++
		d.next = time.Time{}
		if d.failedRounds >= 2 {
			d.next = time.Now().Add(10 * time.Second)
		}
		event("UDP • brak potwierdzenia, przejście na HTTP")
	} else {
		d.failedRounds = 0
		d.next = time.Time{}
		if retried {
			state.UDPRecovered++
			event("UDP • odpowiedź po ponowieniu")
		} else if state.Transport != "UDP" {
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
