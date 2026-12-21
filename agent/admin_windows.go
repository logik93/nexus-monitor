package main

import (
	"bytes"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unsafe"
)

var agent []byte
var base = filepath.Join(os.Getenv("ProgramFiles"), "NexusMonitor")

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
func command(file string, args ...string) *exec.Cmd {
	cmd := exec.Command(file, args...)
	cmd.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	return cmd
}
func traySetup(enable bool) {
	reg := filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe")
	key := `HKLM\Software\Microsoft\Windows\CurrentVersion\Run`
	if !enable {
		check(command(reg, "delete", key, "/v", "NexusTray", "/f").Run())
		fmt.Println("Autostart ikony wylaczony. Usluga pozostaje aktywna.")
		return
	}
	fi, e := os.Lstat(base)
	check(e)
	need(fi.IsDir() && fi.Mode()&os.ModeSymlink == 0, "Nieprawidlowy katalog")
	path := filepath.Join(base, "Nexus-5.4.0.exe")
	if b, _ := os.ReadFile(path); !bytes.Equal(b, agent) {
		tmp, e := os.CreateTemp(base, "tray-")
		check(e)
		defer os.Remove(tmp.Name())
		_, e = tmp.Write(agent)
		check(e)
		check(tmp.Close())
		check(os.Rename(tmp.Name(), path))
	}
	check(command(reg, "add", key, "/v", "NexusTray", "/t", "REG_SZ", "/d", "\""+path+"\" --silent", "/f").Run())
	fmt.Println("Autostart ikony przy logowaniu. Teraz uruchom Nexus-5.4.0.exe z paczki jako zwykly uzytkownik.")
}
func waitFor(s *mgr.Service, want svc.State) bool {
	for i := 0; i < 60; i++ {
		time.Sleep(250 * time.Millisecond)
		v, e := s.Query()
		if e == nil && v.State == want {
			return true
		}
	}
	return false
}
func maintenance(m *mgr.Mgr, mode string) {
	s, e := m.OpenService("NexusMonitor")
	check(e)
	defer s.Close()
	c, e := s.Config()
	check(e)
	exe := filepath.Join(base, "nexus.exe")
	need(strings.EqualFold(strings.Trim(c.BinaryPathName, "\""), exe), "Niestandardowa sciezka. Operacja przerwana.")
	fi, e := os.Lstat(base)
	check(e)
	need(fi.IsDir() && fi.Mode()&os.ModeSymlink == 0, "Sprawdz katalog")
	cfg, e := os.ReadFile(filepath.Join(base, "nexus.conf"))
	check(e)
	f := strings.Fields(string(cfg))
	need(len(f) == 3 && validIP(f[0]) && f[2] == "win", "Brak konfiguracji Windows.")
	backup := filepath.Join(base, "nexus.previous.exe")
	tmp, e := os.MkdirTemp(base, "update-")
	check(e)
	defer os.RemoveAll(tmp)
	next := filepath.Join(tmp, "next.exe")
	original, e := os.ReadFile(exe)
	check(e)
	if mode != "6" {
		image := agent
		if mode == "5" {
			image, e = os.ReadFile(backup)
			check(e)
		}
		need(len(image) > 2 && string(image[:2]) == "MZ", "Niepoprawna kopia")
		if bytes.Equal(original, image) {
			fmt.Println("Ta sama wersja agenta.")
			if mode == "4" {
				st, e := s.Query()
				check(e)
				if st.State == svc.Stopped {
					check(s.Start())
				}
				traySetup(true)
			}
			return
		}
		check(os.WriteFile(next, image, 0755))
		prev := filepath.Join(tmp, "prev.exe")
		check(os.WriteFile(prev, original, 0755))
		check(os.Rename(prev, backup))
	}
	st, e := s.Query()
	check(e)
	if st.State != svc.Stopped {
		if st.State != svc.StopPending {
			_, e = s.Control(svc.Stop)
			check(e)
		}
		need(waitFor(s, svc.Stopped), "Usluga nie zostala zatrzymana")
	}
	if mode != "6" {
		if e = os.Rename(next, exe); e != nil {
			s.Start()
			check(e)
		}
	}
	if e = s.Start(); e != nil || !waitFor(s, svc.Running) {
		if mode != "6" && waitFor(s, svc.Stopped) {
			check(os.WriteFile(next, original, 0755))
			check(os.Rename(next, exe))
			check(s.Start())
			fmt.Println("Przywrocono poprzedni plik uslugi.")
		}
		panic("Nieudany start. Sprawdz services.msc")
	}
	fmt.Println("NexusMonitor RUNNING. IP i klucz zachowane.")
	if mode == "4" {
		traySetup(true)
	}
	if mode == "5" {
		fmt.Println("Przywrocono poprzedni EXE. Wersje sprzed 5.2 nie obsluguja tray. Opcja 7 wylacza autostart ikony.")
	}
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
	acl := command(filepath.Join(os.Getenv("SystemRoot"), "System32", "icacls.exe"), tmpCfg, "/inheritance:r", "/grant:r", "*S-1-5-18:F", "*S-1-5-32-544:F", "*S-1-5-19:R")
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
func elevate(mode string) {
	path, e := os.Executable()
	if e == nil {
		e = windows.ShellExecute(0, u("runas"), u(path), u("--manage-"+mode), nil, 1)
	}
	if e != nil {
		alert("Anulowano lub nie udało się podnieść uprawnień.")
	}
}
func manage(mode string) {
	defer func() {
		if v := recover(); v != nil {
			alert(fmt.Sprint(v))
		}
	}()
	need(windows.GetCurrentProcessToken().IsElevated(), "Wymagane uprawnienia Windows.")
	path, e := os.Executable()
	check(e)
	agent, e = os.ReadFile(path)
	if e == nil && strings.HasPrefix(mode, "port-") {
		configurePort(strings.TrimPrefix(mode, "port-"))
		return
	}
	check(e)
	m, e := mgr.Connect()
	check(e)
	defer m.Disconnect()
	switch mode {
	case "4", "5", "6":
		maintenance(m, mode)
	case "7", "8":
		traySetup(mode == "8")
	case "new", "ip":
		var ipbuf, keybuf [128]uint16
		ip := "192.168.1.103"
		key := ""
		if mode == "ip" {
			b, e := os.ReadFile(filepath.Join(base, "nexus.conf"))
			check(e)
			f := strings.Fields(string(b))
			need(len(f) == 3 && f[2] == "win", "Brak konfiguracji")
			ip = f[0]
			key = f[1]
		}
		t, _ := windows.UTF16FromString(ip)
		copy(ipbuf[:], t)
		type info struct {
			size           uint32
			parent         uintptr
			message, title *uint16
			bitmap         uintptr
		}
		v := info{message: u("Nazwa użytkownika = adres IPv4 ESP32. Hasło = klucz agenta. Przy zmianie IP zostaw hasło puste, aby zachować klucz."), title: u("NEXUS   /   Połączenie z ESP32")}
		v.size = uint32(unsafe.Sizeof(v))
		var save int32
		ret, _, _ := windows.NewLazySystemDLL("credui.dll").NewProc("CredUIPromptForCredentialsW").Call(uintptr(unsafe.Pointer(&v)), ptr(u("NexusMonitor")), 0, 0, uintptr(unsafe.Pointer(&ipbuf)), 128, uintptr(unsafe.Pointer(&keybuf)), 128, uintptr(unsafe.Pointer(&save)), 0x40000|0x80|2)
		if ret == 1223 {
			return
		}
		need(ret == 0, "Nie udało się otworzyć formularza konfiguracji.")
		ip = windows.UTF16ToString(ipbuf[:])
		if keybuf[0] != 0 {
			key = windows.UTF16ToString(keybuf[:])
		}
		need(validIP(ip) && regexp.MustCompile("^[0-9a-f]{32}$").MatchString(key), "Sprawdź IP i klucz agenta.")
		if mode == "new" {
			s, e := m.OpenService("NexusMonitor")
			if e == nil {
				s.Close()
			}
			need(e == windows.ERROR_SERVICE_DOES_NOT_EXIST, "Usługa już istnieje. Użyj Aktualizuj.")
		}
		p := probe(ip, key)
		need(p == "NEXUS READY" || p == "WIN LIVE", "ESP32 nie potwierdziło IP i klucza. Konfiguracja bez zmian.")
		install(m, ip, key)
		traySetup(true)
	default:
		return
	}
	alert(map[string]string{"4": "Agent zaktualizowany. Autostart ikony włączony.", "5": "Przywrócono poprzedni plik usługi. Starsza wersja może nie obsługiwać nowego panelu.", "6": "Uruchomiono usługę ponownie.", "7": "Wyłączono autostart ikony.", "8": "Włączono autostart ikony.", "new": "Usługa zainstalowana.", "ip": "Połączenie skonfigurowane."}[mode])
}
