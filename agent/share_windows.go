package main

import (
	"context"
	"encoding/json"
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

const shareName = `Global\NexusMonitor-53-Stats`

type message struct {
	Status
	Address string
	At      int64
}

var memory = windows.NewLazySystemDLL("kernel32.dll")
var move = memory.NewProc("RtlMoveMemory")

func dashboard(ctx context.Context, ip string) {
	sd, e := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;LS)(A;;GR;;;IU)(A;;GA;;;BA)")
	if e != nil {
		return
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	h, e := windows.CreateFileMapping(windows.InvalidHandle, &sa, 4, 0, 16384, u(shareName))
	if h == 0 {
		return
	}
	defer windows.CloseHandle(h)
	p, e := windows.MapViewOfFile(h, 2, 0, 0, 16384)
	if e != nil {
		return
	}
	defer windows.UnmapViewOfFile(p)
	for ctx.Err() == nil {
		data, _ := json.Marshal(message{snapshot(), ip, time.Now().UnixMilli()})
		if len(data) < 16380 {
			n := uint32(0)
			move.Call(p, uintptr(unsafe.Pointer(&n)), 4)
			move.Call(p+4, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
			n = uint32(len(data))
			move.Call(p, uintptr(unsafe.Pointer(&n)), 4)
		}
		pause(ctx, 250*time.Millisecond)
	}
}
func shared() (message, bool) {
	var d message
	h, _, _ := memory.NewProc("OpenFileMappingW").Call(4, 0, ptr(u(shareName)))
	if h == 0 {
		return d, false
	}
	defer windows.CloseHandle(windows.Handle(h))
	p, e := windows.MapViewOfFile(windows.Handle(h), 4, 0, 0, 16384)
	if e != nil {
		return d, false
	}
	defer windows.UnmapViewOfFile(p)
	var n uint32
	move.Call(uintptr(unsafe.Pointer(&n)), p, 4)
	if n == 0 || n > 16380 {
		return d, false
	}
	b := make([]byte, n)
	move.Call(uintptr(unsafe.Pointer(&b[0])), p+4, uintptr(n))
	if json.Unmarshal(b, &d) != nil || !validIP(d.Address) || time.Now().UnixMilli()-d.At > 2500 {
		return d, false
	}
	return d, true
}
