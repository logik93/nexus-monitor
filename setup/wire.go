package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"golang.org/x/crypto/pbkdf2"
	"io"
	"net"
	"sync"
	"time"
)

var kdfCache struct {
	sync.Mutex
	id  [32]byte
	key []byte
}

func forgetKey() {
	kdfCache.Lock()
	defer kdfCache.Unlock()
	kdfCache.key = nil
	kdfCache.id = [32]byte{}
}
func rootKey(agent bool, secret string, salt []byte) []byte {
	if agent {
		m := hmac.New(sha256.New, []byte(secret))
		m.Write([]byte("NX58-agent"))
		return m.Sum(nil)
	}
	kdfCache.Lock()
	defer kdfCache.Unlock()
	id := sha256.Sum256(append([]byte(secret), salt...))
	if kdfCache.key == nil || kdfCache.id != id {
		kdfCache.key = pbkdf2.Key([]byte(secret), salt, 100000, 32, sha256.New)
		kdfCache.id = id
	}
	return kdfCache.key
}

type link58 struct {
	net.Conn
	aead   cipher.AEAD
	tx, rx uint32
}

func (c *link58) writeRecord(b []byte) error {
	var iv [12]byte
	binary.LittleEndian.PutUint32(iv[8:], c.tx)
	c.tx++
	_, e := c.Write(c.aead.Seal(nil, iv[:], b, nil))
	return e
}
func (c *link58) readRecord(n int) ([]byte, error) {
	var iv [12]byte
	iv[0] = 1
	binary.LittleEndian.PutUint32(iv[8:], c.rx)
	c.rx++
	b := make([]byte, n+16)
	if _, e := io.ReadFull(c, b); e != nil {
		return nil, e
	}
	return c.aead.Open(b[:0], iv[:], b, nil)
}

type answer58 struct {
	code, rate int
	data       []byte
	extra      string
}

func exchange58(ctx context.Context, ip, secret string, op byte, body []byte) (answer58, error) {
	var ans answer58
	if !validIP(ip) || secret == "" || len(body) > 1310720 {
		return ans, fmt.Errorf("Nieprawidłowy adres lub dane")
	}
	wait := 5 * time.Second
	if op >= 20 {
		wait = 1800 * time.Millisecond
	}
	if op == 12 {
		wait = 115 * time.Second
	}
	sock, e := (&net.Dialer{Timeout: 1800 * time.Millisecond}).DialContext(ctx, "tcp4", net.JoinHostPort(ip, "49754"))
	if e != nil {
		return ans, fmt.Errorf("Brak TCP 49754. Sprawdź IP i firmware 5.8 lub nowsze.")
	}
	defer sock.Close()
	sock.SetDeadline(time.Now().Add(wait))
	return transact58(sock, secret, op, body)
}
func transact58(sock net.Conn, secret string, op byte, body []byte) (answer58, error) {
	var ans answer58
	agent := op >= 20
	var hello [52]byte
	copy(hello[:], "NX8")
	if agent {
		hello[3] = 1
	}
	if _, e := rand.Read(hello[4:20]); e != nil {
		return ans, e
	}
	if _, e := sock.Write(hello[:20]); e != nil {
		return ans, e
	}
	if _, e := io.ReadFull(sock, hello[20:]); e != nil {
		return ans, e
	}
	m := hmac.New(sha256.New, rootKey(agent, secret, hello[20:36]))
	m.Write(hello[:])
	block, e := aes.NewCipher(m.Sum(nil))
	if e != nil {
		return ans, e
	}
	aead, e := cipher.NewGCM(block)
	if e != nil {
		return ans, e
	}
	c := link58{Conn: sock, aead: aead}
	head := make([]byte, 8)
	head[0] = op
	if len(body) > 0 {
		head[1] = 1
	}
	binary.LittleEndian.PutUint32(head[4:], uint32(len(body)))
	if e = c.writeRecord(head); e != nil {
		return ans, e
	}
	for len(body) > 0 {
		n := len(body)
		if n > 1024 {
			n = 1024
		}
		if e = c.writeRecord(body[:n]); e != nil {
			return ans, e
		}
		body = body[n:]
	}
	h, e := c.readRecord(20)
	if e != nil {
		return ans, fmt.Errorf("Nie potwierdzono sesji. Sprawdź hasło i połączenie z ESP32.")
	}
	ans.code = int(binary.LittleEndian.Uint16(h))
	ans.rate = int(binary.LittleEndian.Uint16(h[2:]))
	left := binary.LittleEndian.Uint32(h[4:])
	if left > 65536 {
		return ans, fmt.Errorf("Za duża odpowiedź")
	}
	if h[8] != 0 {
		ans.extra = string(h[8:])
	}
	ans.data = make([]byte, 0, left)
	for left > 0 {
		n := left
		if n > 1024 {
			n = 1024
		}
		b, e := c.readRecord(int(n))
		if e != nil {
			return ans, fmt.Errorf("Niepełna odpowiedź ESP32")
		}
		ans.data = append(ans.data, b...)
		left -= n
	}
	return ans, nil
}
func probe(ip, key string) string {
	r, e := exchange58(context.Background(), ip, key, 20, nil)
	if e != nil || r.code != 200 {
		return ""
	}
	return string(r.data)
}
