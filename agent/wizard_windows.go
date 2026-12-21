package main

import (
	"crypto/rand"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// A modal Win32 form uses password edits, never process arguments or clipboard.
var formResult int
var formCallback = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
	if m == 0x10 {
		formResult = 2
		return 0
	}
	if m == 0x111 && (w&65535 == 1 || w&65535 == 2) {
		formResult = int(w & 65535)
		return 0
	}
	return call("DefWindowProcW", h, m, w, l)
})
var formClass bool

func form(title, hint string, labels, defaults []string, secret int, button string, ports ...string) []string {
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := u("NexusForm60")
	if !formClass {
		cl := wc{proc: formCallback, instance: inst, name: name, cursor: call("LoadCursorW", 0, 32512), background: 16}
		cl.size = uint32(unsafe.Sizeof(cl))
		if call("RegisterClassExW", uintptr(unsafe.Pointer(&cl))) == 0 {
			alert("Błąd formularza.")
			return nil
		}
		formClass = true
	}
	height := uintptr(200 + 60*len(labels))
	h := call("CreateWindowExW", 1, ptr(name), ptr(u(title)), 0x80c80000, (call("GetSystemMetrics", 0)-500)/2, (call("GetSystemMetrics", 1)-height)/2, 500, height, hwnd, 0, inst, 0)
	if h == 0 {
		alert("Nie udało się otworzyć formularza.")
		return nil
	}
	if hwnd != 0 {
		call("EnableWindow", hwnd, 0)
	}
	defer func() {
		if hwnd != 0 {
			call("EnableWindow", hwnd, 1)
		}
		call("DestroyWindow", h)
		if hwnd != 0 {
			call("SetActiveWindow", hwnd)
		}
	}()
	font, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("GetStockObject").Call(17)
	child := func(kind, label string, x, y, width, height, style, id uintptr) uintptr {
		v := call("CreateWindowExW", 0, ptr(u(kind)), ptr(u(label)), 0x50000000|style, x, y, width, height, h, id, inst, 0)
		call("SendMessageW", v, 0x30, font, 1)
		return v
	}
	child("STATIC", hint, 20, 14, 450, 60, 0, 0)
	var inputs []uintptr
	for i, label := range labels {
		y := uintptr(74 + 60*i)
		child("STATIC", label, 20, y, 450, 19, 0, 0)
		if i == 0 && len(ports) > 0 {
			combo := child("COMBOBOX", "", 20, y+20, 448, 180, 0x210003, 100)
			for _, port := range ports {
				call("SendMessageW", combo, 0x143, 0, ptr(u(port)))
			}
			if len(ports) == 1 {
				call("SendMessageW", combo, 0x14e, 0, 0)
			}
			inputs = append(inputs, combo)
			continue
		}
		style := uintptr(0x810080)
		if i >= secret {
			style |= 32
		}
		inputs = append(inputs, child("EDIT", defaults[i], 20, y+20, 448, 27, style, uintptr(100+i)))
	}
	child("BUTTON", "Anuluj", 20, height-96, 135, 35, 0x10000, 2)
	child("BUTTON", button, 175, height-96, 293, 35, 0x10001, 1)
	formResult = 0
	call("ShowWindow", h, 5)
	call("SetForegroundWindow", h)
	call("SetFocus", inputs[0])
	var msg [64]byte
	mp := uintptr(unsafe.Pointer(&msg))
	for formResult == 0 {
		if int32(call("GetMessageW", mp, 0, 0, 0)) <= 0 {
			call("PostQuitMessage", 0)
			return nil
		}
		if call("IsDialogMessageW", h, mp) == 0 {
			call("TranslateMessage", mp)
			call("DispatchMessageW", mp)
		}
	}
	if formResult != 1 {
		return nil
	}
	out := make([]string, len(inputs))
	for i, v := range inputs {
		if i == 0 && len(ports) > 0 {
			sel := int32(call("SendMessageW", v, 0x147, 0, 0))
			if sel < 0 || int(sel) >= len(ports) {
				alert("Wybierz port COM płytki.")
				return nil
			}
			out[i] = ports[sel]
			continue
		}
		var buf [256]uint16
		call("GetWindowTextW", v, uintptr(unsafe.Pointer(&buf[0])), 256)
		out[i] = windows.UTF16ToString(buf[:])
	}
	return out
}
func changePassword(web bool) {
	kind, title := "N", "NEXUS • admin"
	if web {
		kind, title = "W", "Panel WWW • view"
	}
	stamp := session
	v := form("Zmiana hasła / "+title, "Użyj 12–48 znaków ASCII bez spacji. Hasła WWW i NEXUS muszą być różne. Po zapisie ESP32 uruchomi się ponownie.", []string{"Nowe hasło", "Powtórz hasło"}, []string{"", ""}, 0, "Zapisz i uruchom ponownie")
	if v == nil || stamp != session || view != 2 {
		return
	}
	if v[0] != v[1] || v[0] == deviceNow.password || !regexp.MustCompile("^[!-~]{12,48}$").MatchString(v[0]) {
		alert("Sprawdź długość i zgodność haseł. Wybierz nowe hasło.")
		return
	}
	if busy {
		alert("Poczekaj na zakończenie odczytu i spróbuj ponownie.")
		return
	}
	networkJob("password", []byte(kind+v[0]))
}
func usbWizard(m *mgr.Mgr) {
	var ports []string
	var buf [512]uint16
	for i := 1; i <= 256; i++ {
		p := fmt.Sprintf("COM%d", i)
		if _, e := windows.QueryDosDevice(u(p), &buf[0], uint32(len(buf))); e == nil {
			ports = append(ports, p)
		}
	}
	need(len(ports) > 0, "Nie wykryto COM. Sprawdź kabel i sterownik CH340.")
	port := ""
	if len(ports) == 1 {
		port = ports[0]
	}
	v := form("NEXUS / konfiguracja USB", "Na ekranie ESP32 powinno być USB SETUP. Aby zmienić ustawienia, przytrzymaj KEY21 przez 4 s podczas resetu EN. Wykryte porty: "+strings.Join(ports, ", "), []string{"Port płytki CH340", "Nazwa sieci Wi-Fi 2,4 GHz", "Hasło Wi-Fi", "Hasło admin NEXUS (12–48 znaków ASCII bez spacji)", "Powtórz hasło admin"}, []string{port, "", "", "", ""}, 2, "Skonfiguruj ESP32 i usługę", ports...)
	if v == nil {
		return
	}
	p := strings.ToUpper(strings.TrimSpace(v[0]))
	ssid, pw, pass := v[1], v[2], v[3]
	need(regexp.MustCompile("^COM[0-9]+$").MatchString(p), "Błędny port")
	need(pass == v[4] && regexp.MustCompile("^[!-~]{12,48}$").MatchString(pass), "Sprawdź hasło administratora i powtórzenie.")
	need(len(ssid) > 0 && len(ssid) <= 32 && len(pw) >= 8 && len(pw) <= 63 && !strings.ContainsAny(ssid+pw, "\r\n"), "Sprawdź nazwę sieci i hasło Wi-Fi.")
	if !yes("Zapisać ustawienia na " + p + " i skonfigurować usługę? Powstanie nowy klucz także dla Proxmox i VM. Po zatwierdzeniu zaczekaj na komunikat z kluczem.") {
		return
	}
	var old *mgr.Service
	var restart bool
	old, err := m.OpenService("NexusMonitor")
	if err == nil {
		defer func() {
			if old != nil {
				old.Close()
			}
		}()
		st, e := old.Query()
		check(e)
		if st.State == svc.Running {
			_, e = old.Control(svc.Stop)
			check(e)
			restart = true
			defer func() {
				if restart {
					old.Start()
				}
			}()
			need(waitFor(old, svc.Stopped), "Nie udało się zatrzymać poprzedniej usługi.")
		}
	} else {
		need(err == windows.ERROR_SERVICE_DOES_NOT_EXIST, "Nie można sprawdzić usługi.")
	}
	ip, key := provision(p, ssid, pw, pass)
	alert("IP ESP32: " + ip + "\nKlucz dla agentów Linux (zapisz prywatnie):\n" + key + "\n\nKliknij OK, aby zweryfikować połączenie i zainstalować usługę.")
	for i := 0; i < 20; i++ {
		r := probe(ip, key)
		if r == "NEXUS READY" || r == "WIN LIVE" {
			if old != nil {
				restart = false
				old.Close()
				old = nil
			}
			install(m, ip, key)
			restart = false
			traySetup(true)
			alert("Gotowe. Administracja → " + ip + " → admin. Hasło WWW ustawisz w Sieć i UDP.")
			return
		}
		time.Sleep(time.Second)
	}
	panic("Brak odpowiedzi ESP32 przez TCP 49754. Sprawdź IP i sieć. Zachowaj klucz.")
}
func provision(p, ssid, pw, pass string) (string, string) {
	b := make([]byte, 16)
	_, e := rand.Read(b)
	check(e)
	key := fmt.Sprintf("%x", b)
	path, e := windows.UTF16PtrFromString(`\\.\` + p)
	check(e)
	h, e := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	check(e)
	defer windows.CloseHandle(h)
	var d windows.DCB
	d.DCBlength = uint32(unsafe.Sizeof(d))
	check(windows.GetCommState(h, &d))
	d.BaudRate = 115200
	d.Flags = 1
	d.ByteSize = 8
	d.Parity = 0
	d.StopBits = 0
	check(windows.SetCommState(h, &d))
	check(windows.SetCommTimeouts(h, &windows.CommTimeouts{ReadIntervalTimeout: 50, ReadTotalTimeoutConstant: 400, WriteTotalTimeoutConstant: 3000}))
	var buf [512]byte
	var n uint32
	var pending string
	sent, ok := false, false
	end := time.Now().Add(60 * time.Second)
	for time.Now().Before(end) {
		check(windows.ReadFile(h, buf[:], &n, nil))
		pending += string(buf[:n])
		if len(pending) > 4096 {
			pending = ""
		}
		for strings.Contains(pending, "\n") {
			var line string
			line, pending, _ = strings.Cut(pending, "\n")
			line = strings.TrimSpace(line)
			if line == "NEXUS READY" && !sent {
				data := []byte("NEXUS\n" + ssid + "\n" + pw + "\n" + pass + "\n" + key + "\n")
				check(windows.WriteFile(h, data, &n, nil))
				need(int(n) == len(data), "Blad zapisu USB")
				sent = true
				end = time.Now().Add(65 * time.Second)
			}
			if line == "ERROR" {
				panic("ESP32 odrzucil dane")
			}
			if sent && line == "OK" {
				ok = true
			}
			if strings.HasPrefix(line, "DISCONNECT reason=") {
				fmt.Println(line)
			}
			if sent && (ok || strings.Contains(line, "native=1")) {
				for _, v := range strings.Fields(line) {
					v = strings.TrimPrefix(v, "IP=")
					if validIP(v) {
						return v, key
					}
				}
			}
		}
	}
	panic("Brak potwierdzenia lub IP. Sprawdz COM, zasilanie i Wi-Fi. Usluga bez zmian.")
}
