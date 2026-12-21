package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"golang.org/x/sys/windows"
	"net"
	"time"
	"unsafe"
)

var ipapi = windows.NewLazySystemDLL("iphlpapi.dll")

func gatewayFor(ip net.IP) string {
	var index uint32
	best := ipapi.NewProc("GetBestInterface")
	if best.Find() != nil {
		return ""
	}
	e, _, _ := best.Call(uintptr(binary.LittleEndian.Uint32(ip)), uintptr(unsafe.Pointer(&index)))
	if e != 0 {
		return ""
	}
	var size uint32
	windows.GetAdaptersInfo(nil, &size)
	if size < uint32(unsafe.Sizeof(windows.IpAdapterInfo{})) || size > 1<<20 {
		return ""
	}
	buf := make([]byte, size)
	first := (*windows.IpAdapterInfo)(unsafe.Pointer(&buf[0]))
	if windows.GetAdaptersInfo(first, &size) != nil {
		return ""
	}
	for a := first; a != nil; a = a.Next {
		if a.Index != index {
			continue
		}
		gw := windows.ByteSliceToString(a.GatewayList.IpAddress.String[:])
		if validIP(gw) && gw != ip.String() {
			return gw
		}
	}
	return ""
}
func probeLoop(ctx context.Context, address string) {
	ip := net.ParseIP(address).To4()
	if ip == nil {
		return
	}
	open, send, closeHandle := ipapi.NewProc("IcmpCreateFile"), ipapi.NewProc("IcmpSendEcho"), ipapi.NewProc("IcmpCloseHandle")
	if open.Find() != nil || send.Find() != nil || closeHandle.Find() != nil {
		return
	}
	h, _, _ := open.Call()
	if h == 0 || h == ^uintptr(0) {
		return
	}
	defer closeHandle.Call(h)
	g, _, _ := open.Call()
	have := g != 0 && g != ^uintptr(0)
	if have {
		defer closeHandle.Call(g)
	}
	echo := func(handle uintptr, target net.IP) int {
		var data [16]byte
		var reply [128]uint32
		n, _, _ := send.Call(handle, uintptr(binary.LittleEndian.Uint32(target)), uintptr(unsafe.Pointer(&data)), 16, 0, uintptr(unsafe.Pointer(&reply)), unsafe.Sizeof(reply), 900)
		if n == 0 || reply[1] != 0 {
			return -1
		}
		return int(reply[2])
	}
	gw := ""
	for i := 0; ctx.Err() == nil; i++ {
		if have && i%15 == 0 {
			gw = gatewayFor(ip)
		}
		start := time.Now()
		ch := make(chan int, 1)
		if gw != "" {
			go func(a net.IP) { ch <- echo(g, a) }(net.ParseIP(gw).To4())
		} else {
			ch <- -2
		}
		ms := echo(h, ip)
		router := <-ch
		mu.Lock()
		state.Pings++
		state.PingMs = ms
		state.Gateway = gw
		state.GatewayMs = router
		if router != -2 {
			state.GatewaySamples++
			if router < 0 {
				state.GatewayFails++
				if ms < 0 {
					state.BothLost++
				}
			} else if ms < 0 {
				state.EspOnly++
			}
		}
		if ms < 0 {
			state.PingFails++
			if !state.PingLost {
				event("ICMP • ESP32 bez odpowiedzi")
			}
		} else if state.PingLost {
			event("ICMP • odpowiedź wróciła")
		}
		state.PingLost = ms < 0
		state.Recent = append(state.Recent, fmt.Sprintf("%s %d %d %d %d %d", start.Format("15:04:05"), ms, router, state.Sent, state.Failed, state.UDPmiss))
		if len(state.Recent) > 120 {
			state.Recent = state.Recent[1:]
		}
		mu.Unlock()
		pause(ctx, 2*time.Second-time.Since(start))
	}
}
