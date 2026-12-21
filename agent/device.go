package main

import (
	"context"
	"fmt"
	"net"
	"strings"
)

func validIP(ip string) bool {
	a := net.ParseIP(ip)
	return a.To4() != nil && a.IsPrivate() && !strings.Contains(ip, ":")
}

var unauthorized = fmt.Errorf("Nieprawidłowy login lub hasło (kod 401).")

func responseError(code int) error {
	switch code {
	case 200:
		return nil
	case 401:
		return unauthorized
	case 403:
		return fmt.Errorf("ESP32 odmówiło wykonania polecenia (kod 403).")
	default:
		return fmt.Errorf("ESP32 odrzuciło operację (kod %d).", code)
	}
}

type device struct{ ip, user, password string }

func (d device) send(path string, body []byte) ([]byte, error) {
	return d.sendExtra(path, body, nil)
}
func (d device) sendExtra(path string, body []byte, extra *string) ([]byte, error) {
	if !validIP(d.ip) || d.user == "" || d.password == "" {
		return nil, fmt.Errorf("Podaj prywatny adres IPv4, login i hasło.")
	}
	if d.user != "admin" {
		return nil, unauthorized
	}
	op := map[string]byte{"/preview": 1, "/edit": 2, "/lcd": 3, "/health": 4, "/guests": 5, "/faults": 6, "/webtest": 7, "/perf": 8, "/study": 9, "/radio": 10, "/network": 11, "/ota": 12, "/www": 13, "/password": 14}[path]
	if op == 0 {
		return nil, fmt.Errorf("Nieznane polecenie")
	}
	ans, e := exchange58(context.Background(), d.ip, d.password, op, body)
	if e != nil {
		return nil, e
	}
	if err := responseError(ans.code); err != nil {
		return nil, err
	}
	data := ans.data
	if extra != nil {
		v := ans.extra
		if len(v) == 12 {
			for i, c := range []byte(v) {
				if c < '0' || c > ':' || (i < 6 && (c == '8' || c == '9')) {
					return nil, fmt.Errorf("Błędny układ ESP32")
				}
			}
			*extra = v
		}
	}
	return data, nil
}

type frame struct {
	cfg        string
	page, mode int
	pix        []uint32
}

func decode(b []byte) (frame, error) {
	var f frame
	bad := fmt.Errorf("Wymagany jest NEXUS 5.8 lub nowszy z podglądem RLE.")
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
