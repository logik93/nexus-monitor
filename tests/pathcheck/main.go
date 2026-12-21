package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

func check(url string, timeout time.Duration) (string, string) {
	var phase int32
	tr := &httptrace.ClientTrace{
		GotConn: func(httptrace.GotConnInfo) { atomic.StoreInt32(&phase, 1) },
		WroteRequest: func(i httptrace.WroteRequestInfo) {
			if i.Err == nil {
				atomic.StoreInt32(&phase, 2)
			}
		},
		GotFirstResponseByte: func() { atomic.StoreInt32(&phase, 3) },
	}
	r, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "URL", ""
	}
	r = r.WithContext(httptrace.WithClientTrace(r.Context(), tr))
	client := http.Client{Timeout: timeout, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(r)
	if err != nil {
		return []string{"TCP_CONNECT", "TCP_WRITE", "HTTP_WAIT", "HTTP_HEADER"}[atomic.LoadInt32(&phase)], ""
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Sprint("HTTP_", res.StatusCode), ""
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 2048))
	if err != nil {
		return "HTTP_BODY", ""
	}
	if !strings.HasPrefix(string(data), "NEXUS OK ") {
		return "OTHER_DEVICE", ""
	}
	return "OK", string(data)
}

func main() {
	ip := "192.168.1.103"
	if len(os.Args) > 1 {
		ip = os.Args[1]
	}
	if a := net.ParseIP(ip); a.To4() == nil || !a.IsPrivate() {
		fmt.Println("Wymagany prywatny adres IPv4")
		return
	}
	name := "Nexus-TCP-" + time.Now().Format("20060102-150405") + ".csv"
	f, e := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		fmt.Println(e)
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Comma = ';'
	w.Write([]string{"czas", "wynik", "ms", "stan_esp32"})
	fmt.Println(ip, name, "8 min, Ctrl+C konczy test")
	begin := time.Now()
	for i := 0; i < 96; i++ {
		time.Sleep(time.Until(begin.Add(time.Duration(i) * 5 * time.Second)))
		t := time.Now()
		status, body := check("http://"+ip+"/health", 1800*time.Millisecond)
		ms := fmt.Sprint(time.Since(t).Milliseconds())
		fmt.Println(t.Format("15:04:05"), status, ms, "ms")
		w.Write([]string{t.Format(time.RFC3339), status, ms, body})
		w.Flush()
		if w.Error() != nil {
			fmt.Println(w.Error())
			return
		}
	}
}
