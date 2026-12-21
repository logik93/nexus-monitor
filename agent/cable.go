package main

import (
	"crypto/hmac"
	"encoding/hex"
	"regexp"
	"strings"
	"time"
)

var validPort = regexp.MustCompile("^COM[1-9][0-9]{0,2}$")
var usbAt time.Time

func usbActive() bool {
	mu.Lock()
	defer mu.Unlock()
	return time.Since(usbAt) < 3*time.Second
}
func signedLine(key, body string) string {
	return body + " " + hex.EncodeToString(mac(key, []byte(body))) + "\n"
}

type cableSession struct {
	pending string
	sent    time.Time
}

func (s *cableSession) onLine(line, key string, now time.Time, read func() string) (string, bool) {
	line = strings.TrimRight(line, "\r\n")
	if len(line) != 86 || line[21] != ' ' || (line[:5] != "NX5? " && line[:5] != "NX5+ ") {
		return "", false
	}
	token := line[5:21]
	if _, e := hex.DecodeString(token); e != nil {
		return "", false
	}
	sig, e := hex.DecodeString(line[22:])
	if e != nil || !hmac.Equal(sig, mac(key, []byte(line[:21]))) {
		return "", false
	}
	if line[3] == '+' {
		if s.pending != token || now.Sub(s.sent) > 3*time.Second {
			return "", false
		}
		s.pending = ""
		return "", true
	}
	s.pending = token
	s.sent = now
	return signedLine(key, "NX5! "+token+" "+read()), false
}
