package main

import (
	"context"
	"encoding/binary"
	"golang.org/x/sys/windows"
	"net"
	"time"
	"unsafe"
)

func probeLoop(ctx context.Context, address string) {
	ip := net.ParseIP(address).To4()
	if ip == nil {
		return
	}
	lib := windows.NewLazySystemDLL("iphlpapi.dll")
	open, send, closeHandle := lib.NewProc("IcmpCreateFile"), lib.NewProc("IcmpSendEcho"), lib.NewProc("IcmpCloseHandle")
	if open.Find() != nil || send.Find() != nil || closeHandle.Find() != nil {
		return
	}
	h, _, _ := open.Call()
	if h == 0 || h == ^uintptr(0) {
		return
	}
	defer closeHandle.Call(h)
	var data [16]byte
	for ctx.Err() == nil {
		var reply [128]uint32
		start := time.Now()
		n, _, _ := send.Call(h, uintptr(binary.LittleEndian.Uint32(ip)), uintptr(unsafe.Pointer(&data)), 16, 0, uintptr(unsafe.Pointer(&reply)), unsafe.Sizeof(reply), 900)
		mu.Lock()
		state.Pings++
		if n == 0 || reply[1] != 0 {
			state.PingFails++
			state.PingMs = -1
			if state.PingFails == 1 || state.PingLost == false {
				event("ICMP • brak odpowiedzi")
			}
			state.PingLost = true
		} else {
			state.PingMs = int(reply[2])
			if state.PingLost {
				event("ICMP • odpowiedź wróciła")
			}
			state.PingLost = false
		}
		mu.Unlock()
		pause(ctx, 2*time.Second-time.Since(start))
	}
}
