package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func validIP(ip string) bool {
	a := net.ParseIP(ip)
	return a.To4() != nil && a.IsPrivate() && !strings.Contains(ip, ":")
}

var unauthorized = fmt.Errorf("Nieprawidłowy login lub hasło (HTTP 401).")

func responseError(code int) error {
	switch code {
	case 200:
		return nil
	case 401:
		return unauthorized
	case 403:
		return fmt.Errorf("ESP32 odmówiło wykonania polecenia (HTTP 403).")
	default:
		return fmt.Errorf("ESP32 odrzuciło operację (HTTP %d).", code)
	}
}

type device struct{ ip, user, password string }

func (d device) send(path string, body []byte) ([]byte, error) {
	if !validIP(d.ip) || d.user == "" || d.password == "" {
		return nil, fmt.Errorf("Podaj prywatny adres IPv4, login i hasło.")
	}
	method := "GET"
	wait := 4 * time.Second
	if body != nil {
		method = "POST"
	}
	if path == "/ota" {
		wait = 110 * time.Second
	}
	req, e := http.NewRequest(method, "http://"+d.ip+path, bytes.NewReader(body))
	if e != nil {
		return nil, e
	}
	req.SetBasicAuth(d.user, d.password)
	req.Header.Set("X-Panel", "1")
	req.Header.Set("X-Size", strconv.Itoa(len(body)))
	req.Header.Set("Content-Type", "application/octet-stream")
	c := http.Client{Timeout: wait, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: client.CheckRedirect}
	resp, e := c.Do(req)
	if e != nil {
		return nil, fmt.Errorf("Brak odpowiedzi ESP32. Sprawdź adres i sieć.")
	}
	defer resp.Body.Close()
	if err := responseError(resp.StatusCode); err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(resp.Body, 65536))
}

type frame struct {
	cfg        string
	page, mode int
	pix        []uint32
}

func decode(b []byte) (frame, error) {
	var f frame
	bad := fmt.Errorf("Wymagany jest NEXUS 5.1 lub 5.2 z podglądem RLE.")
	if len(b) < 35 || b[31] != 'R' || (len(b)-32)%3 != 0 {
		return f, bad
	}
	limits := []byte{10, 10, 10, 10, 3, 10, 10, 10, 10, 3, 3, 6, 10, 10, 10, 10, 2, 2, 2, 9, 1, 1, 1}
	for i, n := range limits {
		if b[i]-'0' > n {
			return f, bad
		}
	}
	f.cfg = string(b[:21])
	f.page = int(b[21] - 48)
	f.mode = int(b[22] - 48)
	f.pix = make([]uint32, 32400)
	j := 0
	for i := 32; i < len(b); i += 3 {
		n := int(b[i])
		if n == 0 || n+j > 32400 {
			return f, bad
		}
		v := uint32(b[i+1])<<8 | uint32(b[i+2])
		col := (v>>11)*255/31<<16 + ((v>>5)&63)*255/63<<8 + (v&31)*255/31
		for k := 0; k < n; k++ {
			f.pix[j] = col
			j++
		}
	}
	if j != 32400 {
		return f, bad
	}
	return f, nil
}
