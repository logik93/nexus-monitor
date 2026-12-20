package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")

func ptr(x *uint16) uintptr { return uintptr(unsafe.Pointer(x)) }
func u(s string) *uint16    { p, _ := syscall.UTF16PtrFromString(s); return p }
func call(name string, args ...uintptr) uintptr {
	v, _, _ := user.NewProc(name).Call(args...)
	return v
}

type wc struct {
	size, style                        uint32
	proc                               uintptr
	extra, win                         int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	small                              uintptr
}
type nid struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	st, mask            uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	flags2              uint32
	guid                [16]byte
	balloon             uintptr
}

var notify nid
var taskbar uintptr

const root = "http://127.0.0.1:49752/"
const releases = "https://github.com/logik93/nexus-monitor/releases"

func icon(color uint32) uintptr {
	var rgba [32 * 32]uint32
	var mask [128]byte
	for i := range rgba {
		x, y := i%32, i/32
		rgba[i] = 0xff101e2b
		if y > 5 && y < 26 && (x >= 6 && x < 10 || x >= 22 && x < 26 || x >= 8 && x < 24 && x >= y-2 && x <= y+2) {
			rgba[i] = color
		}
	}
	return call("CreateIcon", 0, 32, 32, 1, 32, uintptr(unsafe.Pointer(&mask)), uintptr(unsafe.Pointer(&rgba)))
}

var icons [3]uintptr

func tray(op uintptr) { shell.NewProc("Shell_NotifyIconW").Call(op, uintptr(unsafe.Pointer(&notify))) }
func link(url string) { shell.NewProc("ShellExecuteW").Call(0, ptr(u("open")), ptr(u(url)), 0, 0, 1) }
func open() {
	for _, dir := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		file := filepath.Join(os.Getenv(dir), "Microsoft", "Edge", "Application", "msedge.exe")
		if filepath.IsAbs(file) && exec.Command(file, "--app="+root, "--window-size=1020,810").Start() == nil {
			return
		}
	}
	link(root)
}

var updates = make(chan string, 1)

func status(h uintptr) {
	c := &http.Client{Timeout: 1800 * time.Millisecond, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for {
		text := "2NEXUS • usługa lub panel niedostępny"
		r, _ := http.NewRequest("GET", root+"data", nil)
		r.Header.Set("X-Nexus", "1")
		if resp, e := c.Do(r); e == nil {
			var v struct{ CPU, GPU, Age int }
			if json.NewDecoder(resp.Body).Decode(&v) == nil {
				n := 0
				if v.Age < 0 || v.Age >= 12000 {
					n = 2
				} else if v.Age >= 4000 {
					n = 1
				}
				text = fmt.Sprintf("%dNEXUS • %s   CPU %d%%   GPU %d%%", n, []string{"LIVE", "DELAY", "OFFLINE"}[n], v.CPU, v.GPU)
			}
			resp.Body.Close()
		}
		select {
		case updates <- text:
			call("PostMessageW", h, 0x8021, 0, 0)
		default:
		}
		time.Sleep(2 * time.Second)
	}
}
func proc(h, m, w, l uintptr) uintptr {
	if taskbar != 0 && m == taskbar {
		tray(0)
		return 0
	}
	switch m {
	case 0x8021:
		select {
		case v := <-updates:
			notify.icon = icons[v[0]-'0']
			t, _ := syscall.UTF16FromString(v[1:])
			copy(notify.tip[:], t)
			tray(1)
		default:
		}
		return 0
	case 0x8020:
		if l == 0x202 {
			go open()
		}
		if l == 0x205 {
			menu := call("CreatePopupMenu")
			defer call("DestroyMenu", menu)
			for i, label := range []string{"Otwórz NEXUS", "Dziennik agenta", "Aktualizacje i wydania", "Zamknij ikonę"} {
				call("AppendMenuW", menu, 0, uintptr(i+1), ptr(u(label)))
			}
			var pt [2]int32
			call("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
			call("SetForegroundWindow", h)
			cmd := call("TrackPopupMenu", menu, 0x102, uintptr(pt[0]), uintptr(pt[1]), 0, h, 0)
			call("PostMessageW", h, 0, 0, 0)
			switch cmd {
			case 1:
				go open()
			case 2:
				link(root + "#logs")
			case 3:
				link(releases)
			case 4:
				call("DestroyWindow", h)
			}
		}
		return 0
	case 2:
		tray(2)
		call("PostQuitMessage", 0)
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
func main() {
	runtime.LockOSThread()
	name := u("NexusMonitorTray52")
	if call("FindWindowW", ptr(name), 0) != 0 {
		open()
		return
	}
	ins, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	cl := wc{proc: syscall.NewCallback(proc), instance: ins, name: name}
	cl.size = uint32(unsafe.Sizeof(cl))
	if call("RegisterClassExW", uintptr(unsafe.Pointer(&cl))) == 0 {
		return
	}
	h := call("CreateWindowExW", 0, ptr(name), ptr(name), 0, 0, 0, 0, 0, 0, 0, ins, 0)
	if h == 0 {
		return
	}
	taskbar = call("RegisterWindowMessageW", ptr(u("TaskbarCreated")))
	icons = [3]uintptr{icon(0xff6fe6cc), icon(0xffffbd5e), icon(0xffff797e)}
	notify = nid{hwnd: h, size: uint32(unsafe.Sizeof(notify)), id: 1, flags: 7, callback: 0x8020, icon: icons[0]}
	tray(0)
	go status(h)
	if len(os.Args) == 1 {
		go open()
	}
	var msg [64]byte
	p := uintptr(unsafe.Pointer(&msg))
	for int32(call("GetMessageW", p, 0, 0, 0)) > 0 {
		call("TranslateMessage", p)
		call("DispatchMessageW", p)
	}
}
