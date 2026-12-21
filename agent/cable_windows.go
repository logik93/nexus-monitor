package main

import (
	"context"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

func choosePort() {
	ports := []string{"Wyłącz USB"}
	var buf [512]uint16
	for i := 1; i <= 256; i++ {
		name := fmt.Sprintf("COM%d", i)
		if _, e := windows.QueryDosDevice(u(name), &buf[0], uint32(len(buf))); e == nil {
			ports = append(ports, name)
		}
	}
	idx := menu(ports, false)
	if idx < 0 {
		return
	}
	if idx == 0 {
		elevate("port-OFF")
		return
	}
	if yes("Włączyć pomiary przez " + ports[idx] + "? Wybierz wyłącznie port płytki NEXUS z firmware 6.0.0. Zamknij monitor portu szeregowego. Otwarcie portu może zresetować płytkę.") {
		elevate("port-" + ports[idx])
	}
}
func configurePort(port string) {
	need(port == "OFF" || validPort.MatchString(port), "Nieprawidłowy port")
	fi, e := os.Lstat(base)
	check(e)
	need(fi.IsDir() && fi.Mode()&os.ModeSymlink == 0, "Sprawdź katalog usługi")
	f, e := os.CreateTemp(base, "port-")
	check(e)
	defer os.Remove(f.Name())
	_, e = f.WriteString(port)
	ce := f.Close()
	check(e)
	check(ce)
	check(os.Rename(f.Name(), filepath.Join(base, "usb.port")))
	alert("Zapisano ustawienie USB • " + port + ". Sprawdź tryb w Diagnostyce.")
}
func portConfig() string {
	b, _ := os.ReadFile(filepath.Join(base, "usb.port"))
	s := strings.TrimSpace(string(b))
	if validPort.MatchString(s) {
		return s
	}
	return ""
}
func cableStatus(port, msg string) {
	mu.Lock()
	defer mu.Unlock()
	state.USBPort = port
	state.USBStatus = msg
}
func cableLoop(ctx context.Context, key string) {
	for ctx.Err() == nil {
		port := portConfig()
		if port != "" {
			cableStatus(port, "czekam na płytkę")
			if !readPort(ctx, port, key) {
				cableStatus(port, "port niedostępny")
			}
		} else {
			cableStatus("", "wyłączone")
		}
		pause(ctx, 2*time.Second)
	}
}
func readPort(ctx context.Context, port, key string) bool {
	h, e := windows.CreateFile(u("\\\\.\\"+port), windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var d windows.DCB
	d.DCBlength = uint32(unsafe.Sizeof(d))
	if windows.GetCommState(h, &d) != nil {
		return false
	}
	d.Flags = 1
	d.BaudRate = 115200
	d.ByteSize = 8
	d.Parity = 0
	d.StopBits = 0
	if windows.SetCommState(h, &d) != nil || windows.SetCommTimeouts(h, &windows.CommTimeouts{ReadIntervalTimeout: 12, ReadTotalTimeoutConstant: 200, WriteTotalTimeoutConstant: 350}) != nil {
		return false
	}
	var buf [512]byte
	var pending string
	var session cableSession
	var refreshed time.Time
	for ctx.Err() == nil {
		if time.Since(refreshed) >= time.Second {
			if portConfig() != port {
				return true
			}
			refreshed = time.Now()
			if !usbActive() {
				cableStatus(port, "czekam na płytkę")
			}
		}
		var n uint32
		if windows.ReadFile(h, buf[:], &n, nil) != nil {
			return false
		}
		if n == 0 {
			pause(ctx, 10*time.Millisecond)
			continue
		}
		pending += string(buf[:n])
		for strings.Contains(pending, "\n") {
			var line string
			line, pending, _ = strings.Cut(pending, "\n")
			answer, ack := session.onLine(line, key, time.Now(), payload)
			if answer != "" {
				if windows.WriteFile(h, []byte(answer), &n, nil) != nil || int(n) != len(answer) {
					return false
				}
			}
			if ack {
				mu.Lock()
				if time.Since(usbAt) >= 3*time.Second {
					event("USB • " + port + " potwierdzono odbiór")
				}
				usbAt = time.Now()
				success = usbAt
				state.Transport = "USB"
				state.USBStatus = "połączono"
				state.USBok++
				state.Sent++
				state.Code = 200
				mu.Unlock()
			}
		}
		if len(pending) > 1024 {
			pending = ""
		}
	}
	return true
}
