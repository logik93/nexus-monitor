package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed Nexus-Tray.exe
var tray []byte
var base = filepath.Join(os.Getenv("ProgramFiles"), "NexusMonitor")

func elevated() bool {
	if windows.GetCurrentProcessToken().IsElevated() {
		return true
	}
	path, e := os.Executable()
	check(e)
	run, _ := windows.UTF16PtrFromString("runas")
	exe, _ := windows.UTF16PtrFromString(path)
	check(windows.ShellExecute(0, run, exe, nil, nil, 1))
	return false
}
func traySetup(enable bool) {
	reg := filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe")
	key := `HKLM\Software\Microsoft\Windows\CurrentVersion\Run`
	if !enable {
		check(exec.Command(reg, "delete", key, "/v", "NexusTray", "/f").Run())
		fmt.Println("Autostart ikony wylaczony. Usluga pozostaje aktywna.")
		return
	}
	fi, e := os.Lstat(base)
	check(e)
	need(fi.IsDir() && fi.Mode()&os.ModeSymlink == 0, "Nieprawidlowy katalog")
	path := filepath.Join(base, "Nexus-Tray-5.2.0.exe")
	if b, _ := os.ReadFile(path); !bytes.Equal(b, tray) {
		tmp, e := os.CreateTemp(base, "tray-")
		check(e)
		defer os.Remove(tmp.Name())
		_, e = tmp.Write(tray)
		check(e)
		check(tmp.Close())
		check(os.Rename(tmp.Name(), path))
	}
	check(exec.Command(reg, "add", key, "/v", "NexusTray", "/t", "REG_SZ", "/d", "\""+path+"\" --silent", "/f").Run())
	fmt.Println("Autostart ikony przy logowaniu. Teraz uruchom Nexus-Tray.exe z paczki jako zwykly uzytkownik.")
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
