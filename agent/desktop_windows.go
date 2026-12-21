package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")

func ptr(x *uint16) uintptr { return uintptr(unsafe.Pointer(x)) }
func u(s string) *uint16    { p, _ := syscall.UTF16PtrFromString(s); return p }

//go:uintptrescapes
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

var hwnd, instance, hand, arrow uintptr
var gdi = windows.NewLazySystemDLL("gdi32.dll")
var view int
var activity time.Time
var session uint64
var deviceNow device
var pendingResult = make(chan result, 8)

type result struct {
	health     string
	generation uint64
	op         string
	frame      frame
	data       string
	err        error
}

var uploading, starting bool
var serviceIP string

func alert(s string) { call("MessageBoxW", hwnd, ptr(u(s)), ptr(u("NEXUS   /   6.1.0")), 0x40) }
func yes(s string) bool {
	return call("MessageBoxW", hwnd, ptr(u(s)), ptr(u("NEXUS   /   Potwierdzenie")), 0x134) == 6
}
func drawUI() {
	switch view {
	case 0:
		compact()
	case 1:
		login()
	case 2:
		admin()
	}
	call("InvalidateRect", hwnd, 0, 0)
}

type rect struct{ left, top, right, bottom int32 }

const style = 0xca0000

func resize() {
	r := rect{0, 0, int32(width), int32(height)}
	call("AdjustWindowRect", uintptr(unsafe.Pointer(&r)), style, 0)
	w, h := int(r.right-r.left), int(r.bottom-r.top)
	area := rect{}
	call("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&area)), 0)
	if w > int(area.right-area.left) {
		w = int(area.right - area.left)
	}
	if h > int(area.bottom-area.top) {
		h = int(area.bottom - area.top)
	}
	call("SetWindowPos", hwnd, 0, uintptr((int(area.left+area.right)-w)/2), uintptr((int(area.top+area.bottom)-h)/2), uintptr(w), uintptr(h), 4)
}
func paintWindow(h uintptr) {
	var ps [96]byte
	dc := call("BeginPaint", h, uintptr(unsafe.Pointer(&ps)))
	defer call("EndPaint", h, uintptr(unsafe.Pointer(&ps)))
	if len(pixels) == 0 {
		return
	}
	var rc rect
	call("GetClientRect", h, uintptr(unsafe.Pointer(&rc)))
	dib := [11]int32{40, int32(width), -int32(height), 0x200001}
	gdi.NewProc("StretchDIBits").Call(dc, 0, 0, uintptr(rc.right), uintptr(rc.bottom), 0, 0, uintptr(width), uintptr(height), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&dib)), 0, 0xcc0020)
}
func point(l uintptr) (int, int) {
	var r rect
	call("GetClientRect", hwnd, uintptr(unsafe.Pointer(&r)))
	if r.right == 0 || r.bottom == 0 {
		return -1, -1
	}
	return int(int16(l)) * width / int(r.right), int(int16(l>>16)) * height / int(r.bottom)
}
func menu(labels []string, skip bool) int {
	m := call("CreatePopupMenu")
	defer call("DestroyMenu", m)
	for i, label := range labels {
		if skip && (i == 8 || i == 9) {
			continue
		}
		call("AppendMenuW", m, 0, uintptr(i+1), ptr(u(label)))
	}
	var pt [2]int32
	call("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
	call("SetForegroundWindow", hwnd)
	n := call("TrackPopupMenu", m, 0x102, uintptr(pt[0]), uintptr(pt[1]), 0, hwnd, 0)
	call("PostMessageW", hwnd, 0, 0, 0)
	return int(n) - 1
}
func logout() {
	forgetKey()
	editingIP = false
	if recording {
		checkpoint(time.Now())
	}
	session++
	perfLines = nil
	view = 0
	tab = 0
	radioReady = false
	radioInfo = nil
	focus = ""
	hover = ""
	busy = false
	starting = false
	deviceNow = device{}
	fields[2] = ""
	notice = ""
	draft = nil
	moreSlots = false
	lastFrame = frame{}
	drawUI()
	resize()
}
func networkJob(op string, body []byte) {
	if busy || view == 0 {
		return
	}
	d := deviceNow
	if op == "login" {
		d = device{fields[0], fields[1], fields[2]}
		deviceNow = d
	}
	if op == "startStudy" || op == "barsStudy" {
		starting = true
		notice = "Sprawdzam start testu na ESP32…"
	}
	if op == "ota" {
		uploading = true
		notice = "Aktualizacja OTA w toku. Pozostaw zasilanie ESP32 włączone."
	}
	busy = true
	drawUI()
	go func(gen uint64) {
		r := result{generation: gen, op: op}
		path := "/" + op
		switch op {
		case "startStudy", "barsStudy", "stopStudy", "results":
			path = "/study"
		case "readRadio", "testRadio", "confirmRadio", "undoRadio":
			path = "/radio"
		case "ipread", "ipset", "ipconfirm":
			path = "/network"
		case "webstop":
			path = "/www"
		case "login":
			path = "/preview"
		case "spi":
			path = "/perf"
		case "save", "flip", "charts":
			path = "/edit"
		}
		var extra string
		b, e := d.sendExtra(path, body, &extra)
		if path == "/preview" && body == nil && e != nil && e != unauthorized {
			b, e = d.sendExtra(path, body, &extra)
		}
		if op == "startStudy" || op == "barsStudy" {
			// Queue admission and actual start are distinct. Also handle a lost POST response.
			if e != unauthorized {
				time.Sleep(300 * time.Millisecond)
				check, err := d.send("/study", nil)
				if err == nil && strings.HasPrefix(string(check), "running ") {
					if strings.Contains(string(check), "test=bars480") {
						r.op = "barsStudy"
					} else {
						r.op = "startStudy"
					}
					e = nil
					b = check
				} else if err == nil && e == nil {
					e = fmt.Errorf("Płytka nie potwierdziła startu. Spróbuj ponownie.")
				}
			}
		}
		if e == nil {
			if path == "/preview" {
				r.frame, e = decode(b)
				if e == nil {
					r.frame.cfg += extra
				}
			} else {
				r.data = string(b)
			}
		}
		if op == "results" && e == nil {
			h, _ := d.send("/health", nil)
			r.health = string(h)
		}
		r.err = e
		pendingResult <- r
		call("PostMessageW", hwnd, 0x8021, 0, 0)
	}(session)
}
func receiveResult() {
	select {
	case r := <-pendingResult:
		if r.generation != session {
			return
		}
		busy = false
		starting = false
		uploading = false
		if r.op == "results" {
			saveReport(r)
			drawUI()
			return
		}
		if r.err != nil {
			if r.op == "perf" {
				perfLines = nil
			}
			notice = r.err.Error()
			if r.op == "login" {
				fields[2] = ""
				deviceNow = device{}
				focus = "2"
			}
			if view == 2 && r.err == unauthorized {
				logout()
				view = 1
				focus = "2"
				notice = "ESP32 wymaga logowania."
				drawUI()
				return
			}
		} else {
			switch r.op {
			case "startStudy", "barsStudy":
				beginRecording(r.op == "barsStudy", r.data)
			case "stopStudy":
				nextRead = time.Now().Add(time.Second)
			case "login":
				lastFrame = r.frame
				draft = []byte(r.frame.cfg)
				host = r.frame.page
				view = 2
				activity = time.Now()
				fields[2] = ""
				focus = ""
				notice = "Połączono z ESP32"
				if recording {
					tab = 2
					notice = "Rejestracja trwa. Pomiary Windows są zachowane."
				}
				drawUI()
				resize()
			case "spi":
				notice = "Wysłano ustawienie SPI LCD."
			case "perf":
				perfLines = strings.Split(r.data, "\n")
				notice = "Odczytano dane ESP32."
			case "preview":
				lastFrame = r.frame
				if strings.HasPrefix(notice, "Brak odpowiedzi") {
					notice = "Połączono z ESP32"
				}
			case "readRadio":
				if setRadio(r.data) {
					notice = "Odczytano ustawienia ESP32."
				} else {
					notice = "Nieznany format odpowiedzi."
				}
			case "testRadio", "undoRadio":
				radioReady = false
				notice = "Restart ESP32. Za kilka sekund odczytaj ustawienia ponownie."
			case "confirmRadio":
				radioTest = false
				radioReady = false
				notice = "Zapisano profil. Odczytaj ustawienia ponownie."
			case "ipread":
				parts := strings.Split(r.data, ",")
				if len(parts) == 5 && tab == 3 {
					copy(ipForm[:], parts[:3])
					trialIP = parts[3] == "trial"
					focus = "0"
					editingIP = true
					notice = "Adres ESP32 • " + parts[4]
				}
			case "ipset":
				logout()
				alert("Restart ESP32. Zaloguj się na nowym IP. Sieć i UDP → Adres IP ESP32 → Potwierdź adres IP w ciągu 120 s.")
				return
			case "ipconfirm":
				editingIP = false
				notice = "Adres zapisany. Zmień IP agenta w Usługa i aktualizacje."
			case "webstop":
				alert(r.data)
			case "health", "guests", "faults", "webtest":
				alert(r.data)
			case "password":
				logout()
				alert("Hasło zapisane. Poczekaj na restart ESP32 i zaloguj się ponownie.")
				return
			case "ota":
				logout()
				alert("ESP32 potwierdziło zapis. Poczekaj na restart.")
				return
			case "save":
				notice = "Układ zapisany na ESP32."
			default:
				notice = "Polecenie przyjęte."
			}
		}
		drawUI()
	default:
	}
}
func otaFile() {
	type ofn struct {
		size                           uint32
		owner, instance                uintptr
		filter, custom                 *uint16
		maxcustom, index               uint32
		file                           *uint16
		maxfile                        uint32
		title                          *uint16
		maxtitle                       uint32
		dir, caption                   *uint16
		flags                          uint32
		offset, ext                    uint16
		def                            *uint16
		data, hook, template, reserved uintptr
		res, ex                        uint32
	}
	var f [4096]uint16
	filter := []uint16{'O', 'T', 'A', 0, '*', '.', 'b', 'i', 'n', 0, 0}
	a := ofn{owner: hwnd, filter: &filter[0], index: 1, file: &f[0], maxfile: 4096, flags: 0x1808}
	a.size = uint32(unsafe.Sizeof(a))
	ok, _, _ := windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&a)))
	if ok == 0 {
		return
	}
	path := windows.UTF16ToString(f[:])
	name := filepath.Base(path)
	info, e := os.Stat(path)
	if e != nil || info.Size() < 65536 || info.Size() > 1310720 || !strings.Contains(strings.ToUpper(name), "OTA") {
		alert("Wybierz plik aplikacji OTA.bin dla IdeaSpark.")
		return
	}
	b, e := os.ReadFile(path)
	if e != nil || len(b) < 65536 || b[0] != 233 || !bytes.Contains(b, []byte("NEXUS-IDEASPARK-135-V5")) {
		alert("Nieprawidłowy obraz NEXUS.")
		return
	}
	if yes("Wgrać " + name + " do ESP32 i uruchomić urządzenie ponownie?") {
		networkJob("ota", b)
	}
}
func click(id string) {
	if id == "usbsetup" && view == 0 {
		elevate("usbsetup")
		return
	}
	activity = time.Now()
	if id == "" || uploading || starting {
		return
	}
	if view == 0 {
		if id == "admin" {
			view = 1
			focus = "2"
			notice = ""
			drawUI()
			return
		}
		if strings.HasPrefix(id, "chart") {
			i := int(id[5] - 48)
			if n := menu(metrics, false); n >= 0 {
				selected[i] = n
				saveChoice()
			}
			drawUI()
		}
		return
	}
	if id == "back" {
		logout()
		return
	}
	if view == 1 {
		if !busy {
			if id == "login" {
				if recording && fields[0] != recordIP {
					notice = "Test trwa na " + recordIP
					drawUI()
					return
				}
				networkJob("login", nil)
			} else {
				focus = id
			}
		}
		drawUI()
		return
	}
	if recording && id != "study" {
		notice = "Test w toku. Aby zakończyć wcześniej, kliknij Przerwij test."
		drawUI()
		return
	}
	if strings.HasPrefix(id, "tab") {
		editingIP = false
		tab = int(id[3] - 48)
		if tab == 4 && !busy {
			perfLines = nil
			networkJob("perf", nil)
		}
		if tab == 3 && !busy {
			networkJob("readRadio", nil)
		}
		drawUI()
		return
	}
	if id == "clear" {
		baseline = current
		notice = "Liczniki w tym oknie wyzerowano. Raport obejmuje pełną sesję."
		drawUI()
		return
	}
	if !busy && tab == 3 {
		if editingIP {
			switch id {
			case "addr0", "addr1", "addr2":
				focus = id[4:]
			case "ipback":
				editingIP = false
			case "ipconfirm":
				networkJob(id, []byte("confirm"))
			case "ipapply", "ipdhcp":
				data := "dhcp"
				if id == "ipapply" {
					if !validIP(ipForm[0]) || !validIP(ipForm[1]) {
						notice = "Sprawdź adres i bramę."
						drawUI()
						return
					}
					data = strings.Join(ipForm[:], ",")
				}
				if yes("Rozpocząć test IP i ponownie uruchomić ESP32?") {
					networkJob("ipset", []byte(data))
				}
			}
			drawUI()
			return
		}
		if id == "ipread" {
			networkJob(id, nil)
			return
		}
		if id == "cable" {
			choosePort()
			return
		}
		if strings.HasPrefix(id, "radio") && !radioTest {
			n := int(id[5] - 48)
			if v := menu(radioLabels[n], false); v >= 0 {
				radioCfg[n] = v
			}
			drawUI()
			return
		}
		switch id {
		case "readRadio":
			networkJob(id, nil)
		case "webstop":
			i := menu([]string{"Stan i pierwsze hasło WWW", "Włącz panel WWW", "Wyłącz WWW na stałe", "Wstrzymaj na 10 min", "Wstrzymaj na 30 min", "Zmień hasło WWW (view)", "Zmień hasło NEXUS (admin)"}, false)
			if i == 5 || i == 6 {
				changePassword(i == 5)
				return
			}
			if i == 0 {
				networkJob(id, nil)
			}
			if i > 0 && i < 5 {
				networkJob(id, []byte([]string{"", "on", "off", "10", "30"}[i]))
			}
		case "faults", "webtest":
			networkJob(id, nil)
		case "confirmRadio":
			networkJob(id, []byte("confirm"))
		case "undoRadio":
			networkJob(id, []byte("undo"))
		case "testRadio":
			if yes("Rozpocząć test sieci na 120 s? ESP32 uruchomi się ponownie.") {
				networkJob(id, []byte{byte(48 + radioCfg[0]), byte(48 + radioCfg[1]), byte(48 + radioCfg[2])})
			}
		}
		return
	}
	if strings.HasPrefix(id, "svc") {
		mode := id[3:]
		if mode == "5" && !yes("Przywrócić poprzedni plik usługi?") {
			return
		}
		if mode == "ip" && !yes("Zmienić IP i zainstalować ponownie usługę z bieżącego EXE?") {
			return
		}
		elevate(mode)
		return
	}
	if strings.HasPrefix(id, "opt") {
		pos, _ := strconv.Atoi(id[3:])
		skip := pos < 4 || pos == 12 || pos == 13 || (pos >= 21 && pos < 27)
		if n := menu(options(pos), skip); n >= 0 {
			draft[pos] = byte(48 + n)
			notice = "Niezapisane zmiany"
		}
		drawUI()
		return
	}
	switch id {
	case "moreSlots":
		moreSlots = !moreSlots
	case "win":
		host = 0
	case "pve":
		host = 1
	case "reset":
		draft = []byte(lastFrame.cfg)
		notice = "Przywrócono zapisany układ."
	case "export":
		networkJob("results", nil)
	case "study", "barsOnly":
		studyClick(id == "barsOnly")
	default:
		if busy {
			notice = "Trwa komunikacja z ESP32. Spróbuj ponownie."
			drawUI()
			return
		}
		switch id {
		case "s10", "s20", "s40":
			networkJob("spi", []byte(id))
		case "flip", "charts", "lcd":
			networkJob(id, []byte(id))
		case "save":
			networkJob("save", append([]byte(nil), draft...))
		case "health", "guests", "faults":
			networkJob(id, nil)
		case "ota":
			otaFile()
		}
	}
	drawUI()
}
func key(k uintptr) {
	activity = time.Now()
	if k == 27 && !uploading && !starting {
		logout()
		return
	}
	if editingIP && view == 2 && tab == 3 && !busy {
		i, _ := strconv.Atoi(focus)
		if i < 0 || i > 2 {
			return
		}
		if k == 9 {
			focus = strconv.Itoa((i + 1) % 3)
		} else if k == 8 && len(ipForm[i]) > 0 {
			ipForm[i] = ipForm[i][:len(ipForm[i])-1]
		} else if (k == 46 || k >= 48 && k <= 57) && len(ipForm[i]) < 15 {
			ipForm[i] += string(rune(k))
		}
		drawUI()
		return
	}
	if view != 1 || busy {
		return
	}
	i, _ := strconv.Atoi(focus)
	switch k {
	case 9:
		focus = strconv.Itoa((i + 1) % 3)
	case 13:
		click("login")
		return
	case 8:
		if len(fields[i]) > 0 {
			fields[i] = fields[i][:len(fields[i])-1]
		}
	case 22:
		if call("OpenClipboard", hwnd) != 0 {
			h := call("GetClipboardData", 13)
			if h != 0 {
				p, _, _ := kernel.NewProc("GlobalLock").Call(h)
				if p != 0 {
					var buf [129]uint16
					n, _, _ := kernel.NewProc("GlobalSize").Call(h)
					if n > 256 {
						n = 256
					}
					move.Call(uintptr(unsafe.Pointer(&buf)), p, n)
					kernel.NewProc("GlobalUnlock").Call(h)
					fields[i] = ""
					for _, v := range windows.UTF16ToString(buf[:]) {
						if v >= 32 && v <= 126 {
							fields[i] += string(v)
						}
					}
				}
			}
			call("CloseClipboard")
		}
	default:
		if k >= 32 && k <= 126 && len(fields[i]) < 128 {
			fields[i] += string(rune(k))
		}
	}
	drawUI()
}

var localStop context.CancelFunc
var misses int
var tickCount int

func tick() {
	tickCount++
	if v, ok := shared(); ok {
		if localStop != nil {
			localStop()
			localStop = nil
		}
		current = v.Status
		serviceIP = v.Address
		connected = true
		misses = 0
		if view == 0 {
			fields[0] = v.Address
		}
	} else {
		misses++
		if misses >= 3 {
			if misses == 3 || misses%10 == 0 {
				localReason = serviceDescription()
			}
			connected = false
			if localStop == nil {
				ctx, stop := context.WithCancel(context.Background())
				localStop = stop
				go windowsPoll(ctx)
				go pollTemp(ctx)
				go gpuPoll(ctx)
			}
			current = snapshot()
		}
	}
	sampleRecording()
	if current.Total > 0 || current.GPU >= 0 {
		samples = append(samples, current)
		if len(samples) > 120 {
			samples = samples[len(samples)-120:]
		}
	}
	s, c, n := statusColor()
	_ = c
	notify.icon = icons[n]
	tip, _ := syscall.UTF16FromString(fmt.Sprintf("NEXUS   %s   CPU %d%%   GPU %d%%", s, current.CPU, current.GPU))
	copy(notify.tip[:], tip)
	tray(1)
	if view == 2 && !uploading && !starting && sessionExpired(time.Now(), activity, recording, record) {
		logout()
	}
	if call("IsWindowVisible", hwnd) != 0 {
		if view == 2 && tab == 4 && !recording && !busy && tickCount%4 == 0 {
			networkJob("perf", nil)
		}
		if view == 2 && tab == 0 && !recording && !busy && tickCount%2 == 0 {
			networkJob("preview", nil)
		}
		drawUI()
	}
}
func reveal() { call("ShowWindow", hwnd, 9); call("SetForegroundWindow", hwnd); drawUI() }
func hide() {
	if uploading {
		return
	}
	call("ShowWindow", hwnd, 0)
	if view != 0 && !recording && !starting {
		logout()
	}
}
func proc(h, m, w, l uintptr) uintptr {
	if taskbar != 0 && m == taskbar {
		tray(0)
		return 0
	}
	switch m {
	case 0x8021:
		receiveResult()
		return 0
	case 0x8022:
		reveal()
		return 0
	case 0x8020:
		if l == 0x202 {
			reveal()
		}
		if l == 0x205 {
			switch menu([]string{"Pokaż dane", "Administracja", "Zakończ aplikację"}, false) {
			case 0:
				if !uploading && !starting {
					logout()
					reveal()
				}
			case 1:
				reveal()
				if view == 0 {
					click("admin")
				}
			case 2:
				if !uploading && (!recording || yes("Zakończyć aplikację przed końcem pomiaru? Pozostanie raport częściowy.")) {
					if recording {
						checkpoint(time.Now())
					}
					call("DestroyWindow", h)
				}
			}
		}
		return 0
	case 0x200:
		v := at(point(l))
		cursor := arrow
		if v != "" {
			cursor = hand
		}
		call("SetCursor", cursor)
		if v != hover {
			hover = v
			drawUI()
		}
		return 0
	case 0x202:
		click(at(point(l)))
		return 0
	case 0x102:
		key(w)
		return 0
	case 0x113:
		tick()
		return 0
	case 15:
		paintWindow(h)
		return 0
	case 20:
		return 1
	case 0x112:
		if w&0xfff0 == 0xf020 {
			hide()
			return 0
		}
	case 16:
		if recording || starting {
			hide()
			return 0
		}
		if view != 0 && !uploading {
			logout()
		} else {
			hide()
		}
		return 0
	case 2:
		tray(2)
		call("PostQuitMessage", 0)
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
}
func desktop() {
	runtime.LockOSThread()
	if len(os.Args) == 2 && strings.HasPrefix(os.Args[1], "--manage-") {
		manage(strings.TrimPrefix(os.Args[1], "--manage-"))
		return
	}
	name := u("NexusNative53")
	if old := call("FindWindowW", ptr(name), 0); old != 0 {
		call("PostMessageW", old, 0x8022, 0, 0)
		return
	}
	instance, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	icons = [3]uintptr{icon(0xff6fe6cc), icon(0xffffbd5e), icon(0xffff797e)}
	arrow = call("LoadCursorW", 0, 32512)
	hand = call("LoadCursorW", 0, 32649)
	cl := wc{proc: syscall.NewCallback(proc), instance: instance, name: name, icon: icons[0], small: icons[0], cursor: arrow}
	cl.size = uint32(unsafe.Sizeof(cl))
	if call("RegisterClassExW", uintptr(unsafe.Pointer(&cl))) == 0 {
		alert("Błąd rejestracji okna.")
		return
	}
	hwnd = call("CreateWindowExW", 0, ptr(name), ptr(u("NEXUS Monitor")), style, 0, 0, 420, 460, 0, 0, instance, 0)
	if hwnd == 0 {
		alert("Błąd tworzenia okna.")
		return
	}
	taskbar = call("RegisterWindowMessageW", ptr(u("TaskbarCreated")))
	notify = nid{hwnd: hwnd, size: uint32(unsafe.Sizeof(notify)), id: 1, flags: 7, callback: 0x8020, icon: icons[0]}
	loadChoice()
	current = snapshot()
	tray(0)
	tick()
	drawUI()
	resize()
	call("SetTimer", hwnd, 1, 500, 0)
	if len(os.Args) < 2 || os.Args[1] != "--silent" {
		reveal()
	}
	var msg [64]byte
	for int32(call("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0)) > 0 {
		call("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		call("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
}
func prefsPath() string {
	dir, e := os.UserConfigDir()
	if e != nil {
		return ""
	}
	return filepath.Join(dir, "NexusMonitor", "graphs.json")
}
func saveChoice() {
	p := prefsPath()
	if p == "" {
		return
	}
	b, _ := json.Marshal(selected)
	os.MkdirAll(filepath.Dir(p), 0700)
	os.WriteFile(p, b, 0600)
}
func loadChoice() {
	b, e := os.ReadFile(prefsPath())
	var a []int
	if e == nil && json.Unmarshal(b, &a) == nil && len(a) == 2 && a[0] >= 0 && a[1] >= 0 && a[0] < len(metrics) && a[1] < len(metrics) {
		copy(selected[:], a)
	}
}
