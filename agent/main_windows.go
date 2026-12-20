package main

import (
	"golang.org/x/sys/windows/svc"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var smi = filepath.Join(os.Getenv("SystemRoot"), "System32", "nvidia-smi.exe")
var dll = syscall.NewLazyDLL("kernel32.dll")

func stats() (int, int, int, int) {
	var i, k, u uint64
	var m [16]uint32
	m[0] = 64
	dll.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&i)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	ok, _, _ := dll.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m)))
	ram, total := -1, -1
	if ok != 0 {
		t := uint64(m[2]) | uint64(m[3])<<32
		a := uint64(m[4]) | uint64(m[5])<<32
		total = int(t >> 20)
		ram = int((t - a) >> 20)
	}
	return load(k+u, i), ram, -1, total
}

type service struct{}

func (service) Execute(_ []string, q <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32) {
	stop := make(chan struct{})
	done := make(chan struct{})
	s <- svc.Status{State: svc.StartPending}
	go func() { run(stop); close(done) }()
	s <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for {
		select {
		case <-done:
			return false, 1
		case c := <-q:
			switch c.Cmd {
			case svc.Interrogate:
				s <- c.CurrentStatus
			case svc.Stop, svc.Shutdown:
				s <- svc.Status{State: svc.StopPending}
				close(stop)
				<-done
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
		run(make(chan struct{}))
	}
}
