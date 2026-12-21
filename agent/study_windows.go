package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func studyClick(bars bool) {
	if busy {
		return
	}
	if recording {
		if yes("Zakończyć wcześniej i zapisać zebrane dane?") && recording {
			networkJob("stopStudy", []byte("stop"))
		}
		return
	}
	if !connected || (current.Agent != "5.3.4" && current.Agent != "5.3.5" && current.Agent != "5.4.0" && current.Agent != "5.5.0" && current.Agent != "5.6.0" && current.Agent != "5.8.0" && current.Agent != "6.0.0" && current.Agent != "6.0.1" && current.Agent != "6.1.0") || serviceIP != deviceNow.ip {
		alert("Najpierw zaktualizuj usługę Windows do 6.0.0 i sprawdź, czy wysyła dane do tego ESP32.")
		return
	}
	if bars {
		if yes("Rozpocząć 8 minut ciągłego wyświetlania pasków? Zamknij podgląd WWW. Możesz zminimalizować okno. Nie naciskaj KEY21. Raport zapisze się automatycznie.") {
			networkJob("barsStudy", []byte("bars"))
		}
		return
	}
	if yes("Zacząć test na 7 min 30 s? Zamknij podgląd WWW. Możesz zminimalizować okno. Nie naciskaj KEY21. W trzecim etapie LCD zatrzyma się celowo na 90 s. Po teście program zapisze raport w folderze użytkownika.") {
		networkJob("startStudy", []byte("start"))
	}
}

var recordIP, partialPath string
var lastSave time.Time

func checkpoint(now time.Time) {
	out := record
	out.Ended = now
	out.End = current
	out.ESP32 = "Windows • w trakcie pomiaru"
	if partialPath != "" {
		if err := writeReport(partialPath, out); err != nil {
			notice = "Nie udało się zapisać kopii pomiarów."
		}
	}
	lastSave = now
}
func beginRecording(bars bool, reply string) {
	t := time.Now()
	activity = t
	recordIP = deviceNow.ip
	record = experiment{BarsOnly: bars, Begin: current, Started: t}
	record.Started = t.Add(-elapsedStudy(reply, record.duration()))
	record.StartReply = reply
	partialPath = ""
	if dir, e := os.UserHomeDir(); e == nil {
		partialPath = filepath.Join(dir, t.Format("Nexus-test-20060102-150405.000.partial.json"))
	}
	record.sample(t, current, connected)
	baseline = current
	recording = true
	tab = 2
	checkpoint(t)
	nextRead = record.Started.Add(time.Duration(record.duration()+1) * time.Second)
	notice = "Test w toku. Możesz zminimalizować panel. Kopia pomiarów co 30 s."
}
func sampleRecording() {
	if !recording {
		return
	}
	now := time.Now()
	record.sample(now, current, connected)
	if now.Sub(lastSave) >= 30*time.Second {
		checkpoint(now)
	}
	if !now.Before(nextRead) && view != 2 {
		saveReport(result{err: fmt.Errorf("Wylogowano z panelu. Zachowano pomiary Windows.")})
		return
	}
	if !busy && !now.Before(nextRead) {
		networkJob("results", nil)
	}
}
func saveReport(r result) {
	now := time.Now()
	if recording && view == 2 && now.Sub(record.Started) < time.Duration(record.duration()+25)*time.Second && (r.err != nil || strings.HasPrefix(r.data, "running")) {
		nextRead = now.Add(3 * time.Second)
		notice = "Oczekiwanie na wynik ESP32. Pomiary Windows są zachowane."
		return
	}
	out := record
	if !recording {
		out = experiment{}
	}
	wasRecording := recording
	recording = false
	if wasRecording {
		activity = now
	}
	out.Ended = now
	out.End = current
	out.ESP32 = r.data
	out.Health = r.health
	note := ""
	if r.err != nil {
		out.ESP32 = r.err.Error()
		note = "Brak wyniku ESP32. Gdy połączenie wróci, zapisz także raport ręczny.\n"
	} else if strings.TrimSpace(r.data) == "idle" && !out.Started.IsZero() {
		note = "Urządzenie nie ma wyniku. Sprawdź, czy ESP32 uruchomiło się ponownie.\n"
	} else if strings.HasPrefix(r.data, "cancelled") || strings.HasPrefix(r.data, "running") {
		note = "Wynik częściowy.\n"
	}
	record = experiment{}
	dir, err := os.UserHomeDir()
	path := filepath.Join(dir, now.Format("Nexus-test-20060102-150405.000.json"))
	if err == nil {
		err = writeReport(path, out)
	}
	if err != nil {
		alert("Błąd zapisu raportu. " + err.Error())
		return
	}
	if wasRecording && partialPath != "" {
		os.Remove(partialPath)
		partialPath = ""
	}
	if wasRecording && view == 2 && call("IsWindowVisible", hwnd) == 0 {
		logout()
	}
	notice = "Zapisano " + filepath.Base(path)
	alert(note + "Zapisano raport w " + path)
}
