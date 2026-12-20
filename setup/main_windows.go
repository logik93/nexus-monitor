package main

import (
	"bufio"
	"crypto/rand"
	_ "embed"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unsafe"
)

//go:embed nexus.exe
var agent []byte
var in = bufio.NewReader(os.Stdin)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func need(b bool, s string) {
	if !b {
		panic(s)
	}
}
func ask(s string, hidden bool) string {
	fmt.Print(s + " ")
	if hidden {
		h := windows.Handle(os.Stdin.Fd())
		var m uint32
		check(windows.GetConsoleMode(h, &m))
		check(windows.SetConsoleMode(h, m&^windows.ENABLE_ECHO_INPUT))
		defer windows.SetConsoleMode(h, m)
		defer fmt.Println()
	}
	line, e := in.ReadString(10)
	check(e)
	return strings.TrimRight(line, "\r\n")
}
func usb() (string, string) {
	p := strings.ToUpper(strings.TrimSpace(ask("Port USB (np. COM5):", false)))
	need(regexp.MustCompile("^COM[0-9]+$").MatchString(p), "Bledny port")
	ssid := ask("Nazwa Wi-Fi 2.4 GHz:", false)
	pw := ask("Haslo Wi-Fi (ukryte):", true)
	pass := ask("Nowe haslo admin (12-48 liter ASCII i cyfr):", true)
	need(regexp.MustCompile("^[a-zA-Z0-9]{12,48}$").MatchString(pass) && pass == ask("Powtorz haslo admin:", true), "Sprawdz haslo panelu")
	need(len(ssid) > 0 && len(ssid) <= 32 && len(pw) >= 8 && len(pw) <= 63, "Sprawdz nazwe sieci i haslo Wi-Fi")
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
	fmt.Println("Czekam na USB SETUP. Jesli brak odpowiedzi, nacisnij EN. Przy ponownej konfiguracji trzymaj KEY21 przez 4 s podczas resetu EN.")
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
				fmt.Println("Zapisz klucz agentow prywatnie:", key)
			}
			if line == "ERROR" {
				panic("ESP32 odrzucil dane")
			}
			if sent && line == "OK" {
				ok = true
				fmt.Println("Zapis potwierdzony. Czekam na Wi-Fi...")
			}
			if strings.HasPrefix(line, "DISCONNECT reason=") {
				fmt.Println(line)
			}
			if sent && (ok || strings.Contains(line, "http=1")) {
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
func validIP(ip string) bool {
	a := net.ParseIP(ip)
	return a.To4() != nil && a.IsPrivate() && !strings.Contains(ip, ":")
}
func probe(ip, key string) string {
	client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := http.NewRequest("GET", "http://"+ip+"/check", nil)
	check(e)
	r.Header.Set("X-Key", key)
	res, e := client.Do(r)
	if e != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(res.Body, 32))
	return string(b)
}
func install(m *mgr.Mgr, ip, key string) {
	const name = "NexusMonitor"
	dir := filepath.Join(os.Getenv("ProgramFiles"), name)
	exe := filepath.Join(dir, "nexus.exe")
	cfg := filepath.Join(dir, "nexus.conf")
	check(os.MkdirAll(dir, 0755))
	fi, e := os.Lstat(dir)
	check(e)
	need(fi.IsDir() && fi.Mode()&os.ModeSymlink == 0, "Sprawdz katalog instalacji")
	tmp, e := os.MkdirTemp(dir, "stage-")
	check(e)
	defer os.RemoveAll(tmp)
	tmpExe := filepath.Join(tmp, "nexus.exe")
	tmpCfg := filepath.Join(tmp, "nexus.conf")
	check(os.WriteFile(tmpExe, agent, 0755))
	check(os.WriteFile(tmpCfg, nil, 0600))
	acl := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "icacls.exe"), tmpCfg, "/inheritance:r", "/grant:r", "*S-1-5-18:F", "*S-1-5-32-544:F", "*S-1-5-19:R")
	check(acl.Run())
	check(os.WriteFile(tmpCfg, []byte(ip+" "+key+" win\r\n"), 0600))
	old, e := m.OpenService(name)
	if e == nil {
		c, e := old.Config()
		check(e)
		need(strings.EqualFold(strings.Trim(c.BinaryPathName, "\""), exe), "Istniejaca usluga ma inna sciezke. Przerwano.")
		st, e := old.Query()
		check(e)
		if st.State != svc.Stopped && st.State != svc.StopPending {
			_, e = old.Control(svc.Stop)
			check(e)
		}
		for i := 0; i < 60 && st.State != svc.Stopped; i++ {
			time.Sleep(250 * time.Millisecond)
			st, e = old.Query()
			check(e)
		}
		need(st.State == svc.Stopped, "Nie udalo sie zatrzymac uslugi")
		check(old.Delete())
		check(old.Close())
	} else if e != windows.ERROR_SERVICE_DOES_NOT_EXIST {
		check(e)
	}
	check(os.Rename(tmpExe, exe))
	check(os.Rename(tmpCfg, cfg))
	var s *mgr.Service
	for i := 0; i < 40; i++ {
		s, e = m.CreateService(name, exe, mgr.Config{DisplayName: name, StartType: mgr.StartAutomatic, ServiceStartName: `NT AUTHORITY\LocalService`, ErrorControl: mgr.ErrorNormal})
		if e != windows.ERROR_SERVICE_MARKED_FOR_DELETE {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	check(e)
	defer s.Close()
	check(s.Start())
	for i := 0; i < 30; i++ {
		time.Sleep(500 * time.Millisecond)
		st, e := s.Query()
		check(e)
		if st.State == svc.Running {
			fmt.Println("NexusMonitor RUNNING, autostart aktywny.")
			return
		}
	}
	panic("Sprawdz stan NexusMonitor w services.msc")
}
func main() {
	if !windows.GetCurrentProcessToken().IsElevated() {
		if !elevated() {
			return
		}
	}
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("BLAD:", e)
		}
		fmt.Println("Enter zamyka okno.")
		in.ReadString(10)
	}()
	fmt.Println("NEXUS ADMIN 5.2 / Windows 11 x64")
	m, e := mgr.Connect()
	check(e)
	defer m.Disconnect()
	var ip, key string
	fmt.Println(`4   Aktualizuj usluge i zainstaluj tray (zachowaj IP i klucz)
5   Przywroc poprzedni plik uslugi
6   Uruchom ponownie usluge
7   Wylacz autostart ikony
8   Zainstaluj / wlacz autostart ikony

1   Konfiguracja USB i nowa instalacja
2   Nowa instalacja z IP i kluczem
3   Zmien IP i zainstaluj usluge z obecnym kluczem
0   Wyjdz`)
	mode := ask("Wybor:", false)
	switch mode {
	case "4", "5", "6":
		maintenance(m, mode)
		return
	case "7", "8":
		traySetup(mode == "8")
		return
	case "1":
		ip, key = usb()
	case "3":
		b, e := os.ReadFile(filepath.Join(os.Getenv("ProgramFiles"), "NexusMonitor", "nexus.conf"))
		check(e)
		f := strings.Fields(string(b))
		need(len(f) == 3 && f[2] == "win", "Brak konfiguracji laptopa")
		key = f[1]
		ip = strings.TrimSpace(ask("IP ESP32 (Enter = "+f[0]+"):", false))
		if ip == "" {
			ip = f[0]
		}
	case "2":
		ip = ask("Prywatny IPv4 ESP32:", false)
		key = ask("Klucz agentow:", true)
	default:
		return
	}
	need(validIP(ip) && regexp.MustCompile("^[0-9a-f]{32}$").MatchString(key), "Sprawdz IP i klucz")
	fmt.Printf("Panel http://%s/ login admin\n", ip)
	ready := false
	for i := 0; i < 4; i++ {
		r := probe(ip, key)
		if r == "NEXUS READY" || r == "WIN LIVE" {
			ready = true
			break
		}
		time.Sleep(time.Second)
	}
	need(ready, "Brak potwierdzenia z Nexus 5. Sprawdz IP i klucz. Usluga bez zmian.")
	fmt.Println("ESP32 OK. Instalacja NexusMonitor...")
	install(m, ip, key)
	traySetup(true)
	time.Sleep(13 * time.Second)
	if probe(ip, key) == "WIN LIVE" {
		fmt.Println("WIN LIVE - ESP32 odbiera dane.")
	} else {
		fmt.Println("Brak potwierdzenia WIN LIVE. Sprawdz panel i sterowniki.")
	}
}
