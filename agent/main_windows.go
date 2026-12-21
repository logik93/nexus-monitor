package main

import (
	"context"
	"golang.org/x/sys/windows/svc"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var smi = filepath.Join(os.Getenv("SystemRoot"), "System32", "nvidia-smi.exe")
var dll = syscall.NewLazyDLL("kernel32.dll")

func cpuRead() int {
	var i, k, u uint64

	dll.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	return load(k+u, i)
}
func ramRead() (int, int) {
	var m [16]uint32
	m[0] = 64
	ok, _, _ := dll.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m)))
	ram, total := -1, -1
	if ok != 0 {
		t := uint64(m[2]) | uint64(m[3])<<32
		a := uint64(m[4]) | uint64(m[5])<<32
		total = int(t >> 20)
		ram = int((t - a) >> 20)
	}
	return ram, total
}

type service struct{}

func (service) Execute(_ []string, q <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32) {
	stop := make(chan struct{})
	done := make(chan struct{})
	s <- svc.Status{State: svc.StartPending}
	go func() { run(stop); close(done) }()
	s <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	var guard supervision
	guard.stalled(time.Now(), cycles.Load())
	for {
		select {
		case <-ticker.C:
			if guard.stalled(time.Now(), cycles.Load()) {
				close(stop)
				return true, 6001
			}
		case <-done:
			return true, 6002
		case c := <-q:
			switch c.Cmd {
			case svc.Interrogate:
				s <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				s <- svc.Status{State: svc.StopPending}
				close(stop)
				select {
				case <-done:
				case <-time.After(8 * time.Second):
				}
				return false, 0
			}
		}
	}
}
func main() {
	if _, e := os.Stat(smi); e != nil {
		smi = filepath.Join(os.Getenv("ProgramFiles"), "NVIDIA Corporation", "NVSMI", "nvidia-smi.exe")
	}
	if b, _ := svc.IsWindowsService(); b {
		svc.Run("NexusMonitor", service{})
	} else {
		desktop()
	}
}

func stats() (int, int, int, int) { r, t := ramRead(); return cpuRead(), r, -1, t }
func windowsPoll(ctx context.Context) {
	go func() {
		for ctx.Err() == nil {
			t := time.Now()
			v := cpuRead()
			mu.Lock()
			state.CPU = v
			cpuAt = time.Now()
			state.CPUMs = time.Since(t).Milliseconds()
			mu.Unlock()
			pause(ctx, 500*time.Millisecond)
		}
	}()
	for ctx.Err() == nil {
		t := time.Now()
		r, total := ramRead()
		mu.Lock()
		state.RAM = r
		state.Total = total
		ramAt = time.Now()
		state.RAMMs = time.Since(t).Milliseconds()
		mu.Unlock()
		pause(ctx, 500*time.Millisecond)
	}
}

func quiet(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
