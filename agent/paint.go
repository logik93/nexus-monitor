package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

//go:embed ui.atlas.gz
var compressed []byte

type glyph struct {
	w     int
	alpha []byte
}

var faces [6]map[rune]glyph

func init() {
	for i := range faces {
		faces[i] = map[rune]glyph{}
	}
	gz, _ := gzip.NewReader(bytes.NewReader(compressed))
	raw, _ := io.ReadAll(gz)
	gz.Close()
	for len(raw) >= 6 {
		r := rune(binary.LittleEndian.Uint32(raw))
		w := int(raw[5])
		end := 6 + 44*(w+3)
		faces[raw[4]][r] = glyph{w, raw[6:end]}
		raw = raw[end:]
	}
}

const (
	bg    = 0x090f17
	card  = 0x101d29
	edge  = 0x283a4b
	fg    = 0xf0f6ff
	muted = 0x9caec2
	mint  = 0x74e5cc
	red   = 0xff858b
	gold  = 0xffc478
	black = 0x090a13
	input = 0x192b3e
)

type hit struct {
	x, y, w, h int
	id         string
}

var width, height int
var pixels []uint32
var targets []hit
var hover, focus string

func begin(w, h int) {
	width = w
	height = h
	if len(pixels) != w*h {
		pixels = make([]uint32, w*h)
	}
	for i := range pixels {
		pixels[i] = bg
	}
	targets = targets[:0]
}
func at(x, y int) string {
	for _, t := range targets {
		if x >= t.x && y >= t.y && x < t.x+t.w && y < t.y+t.h {
			return t.id
		}
	}
	return ""
}
func box(x, y, w, h int, c uint32) {
	for j := y; j < y+h && j < height; j++ {
		if j < 0 {
			continue
		}
		for i := x; i < x+w && i < width; i++ {
			if i >= 0 {
				pixels[j*width+i] = c
			}
		}
	}
}
func round(x, y, w, h, r int, c uint32) {
	for j := 0; j < h; j++ {
		d := r - j
		if j >= h-r {
			d = j - h + r + 1
		}
		a := 0
		if d > 0 {
			a = r - int(math.Sqrt(float64(r*r-d*d))+.5)
		}
		box(x+a, y+j, w-2*a, 1, c)
	}
}
func panel(x, y, w, h int, c uint32) { round(x, y, w, h, 13, edge); round(x+1, y+1, w-2, h-2, 12, c) }
func mix(a, b, t uint32) uint32 {
	return ((((a&0xff00ff)*(256-t) + (b&0xff00ff)*t) >> 8) & 0xff00ff) | ((((a&0xff00)*(256-t) + (b&0xff00)*t) >> 8) & 0xff00)
}
func size(s string, n int) int {
	a := 0
	for _, r := range s {
		a += faces[n][r].w
	}
	return a
}
func text(x, y int, s string, n int, c uint32) {
	for _, r := range s {
		g, ok := faces[n][r]
		if !ok {
			g = faces[n]['?']
		}
		for i, t := range g.alpha {
			if t == 0 {
				continue
			}
			xx, yy := x+i%(g.w+3), y+i/(g.w+3)
			if xx >= 0 && xx < width && yy >= 0 && yy < height {
				p := yy*width + xx
				pixels[p] = mix(pixels[p], c, uint32(t)+1)
			}
		}
		x += g.w
	}
}
func right(x, y int, s string, n int, c uint32) { text(x-size(s, n), y, s, n, c) }
func btn(x, y, w, h int, id, label string, active bool) {
	targets = append(targets, hit{x, y, w, h, id})
	b, c := uint32(input), uint32(fg)
	if active {
		b = mint
		c = bg
	}
	if id == hover {
		b = mix(b, fg, 34)
	}
	round(x, y, w, h, 7, b)
	n := 2
	if size(label, n) > w-10 {
		n = 0
	}
	text(x+(w-size(label, n))/2, y+(h-17)/2, label, n, c)
}

var metrics = []string{"CPU", "RAM", "GPU", "GPU TEMP", "CPU TEMP", "VRAM", "ESP32", "PING"}
var accents = []uint32{0xbf90ff, mint, 0x68cfff, gold, red, 0x99acff, 0x67dcd8, 0x90d58f}
var selected = [2]int{0, 1}
var samples []Status
var current Status
var connected bool
var localReason string
var lastFrame frame
var moreSlots bool
var draft []byte
var host, tab int
var perfLines []string
var fields = [3]string{"192.168.1.103", "admin", ""}
var notice string
var busy bool

func format(s Status, id int) (string, int) {
	v, m, suf := s.CPU, 100, "%"
	switch id {
	case 1:
		v = s.RAM
		m = s.Total
	case 2:
		v = s.GPU
	case 3:
		v = s.GTemp
		suf = " °C"
	case 4:
		v = s.Temp
		suf = " °C"
	case 5:
		v = s.Used
		m = s.VRAM
	case 7:
		v = s.PingMs
		m = 250
		suf = " ms"
		if s.Pings == 0 {
			v = -1
		}
	case 6:
		v = int(s.TCPMs)
		if s.Transport == "UDP" {
			v = int(s.UDPms)
		}
		m = 500
		suf = " ms"
		if s.Code != 200 {
			v = -1
		}
	}
	if v < 0 || m <= 0 {
		return "–", -1
	}
	p := v * 100 / m
	if p > 100 {
		p = 100
	}
	if id == 1 || id == 5 {
		return strings.ReplaceAll(fmt.Sprintf("%.1f z %.0f GB", float64(v)/1024, float64(m)/1024), ".", ","), p
	}
	return fmt.Sprint(v) + suf, p
}
func chart(x, y, w, h, id int) {
	c := accents[id]
	prev := -1
	for j := 0; j <= 2; j++ {
		for i := 0; i < w; i += 6 {
			box(x+i, y+j*h/2, 2, 1, 0x344055)
		}
	}
	for i, s := range samples {
		_, v := format(s, id)
		xx := x + w - 4 - (len(samples)-1-i)*(w-8)/119
		if v >= 0 {
			v = v * h / 100
			from := xx
			if prev >= 0 {
				from = x + w - 4 - (len(samples)-i)*(w-8)/119
			}
			last := prev
			for j := from; j <= xx; j++ {
				t := v
				if xx > from {
					t = prev + (v-prev)*(j-from)/(xx-from)
				}
				for k := 0; k < t; k++ {
					box(j, y+h-k, 1, 1, mix(black, c, 10+uint32(k*82/h)))
				}
				if last < 0 {
					last = t
				}
				hi, lo := t, last
				if hi < lo {
					hi, lo = lo, hi
				}
				box(j, y+h-hi-1, 2, hi-lo+3, c)
				last = t
			}
			if i == len(samples)-1 {
				box(xx-3, y+h-v-3, 6, 6, fg)
			}
		}
		prev = v
	}
}
func statusColor() (string, uint32, int) {
	if !connected {
		return "LOKALNIE", gold, 1
	}
	if current.Age < 0 || current.Age >= 12000 {
		return "OFFLINE", red, 2
	}
	if current.Age >= 4000 {
		return "DELAY", gold, 1
	}
	return "LIVE", mint, 0
}
func compact() {
	begin(404, 422)
	text(20, 16, "N E X U S", 2, fg)
	text(113, 16, "/  6.1.0", 2, mint)
	label, c, _ := statusColor()
	right(383, 16, "•  "+label, 2, c)
	panel(15, 51, 374, 297, black)
	for i, id := range selected {
		y := 64 + 139*i
		v, _ := format(current, id)
		text(32, y+4, metrics[id], 5, 0xc1c4d2)
		right(372, y+4, v, 5, fg)
		chart(33, y+54, 338, 65, id)
		targets = append(targets, hit{20, y, 362, 132, fmt.Sprint("chart", i)})
	}
	prompt := "Administracja"
	if recording {
		prompt = "Test w toku • Zaloguj się"
	}
	if recording {
		prompt = "Test • Logowanie"
	}
	btn(15, 362, 193, 44, "admin", prompt, true)
	btn(216, 362, 173, 44, "usbsetup", "Konfiguracja USB", false)
}
func login() {
	begin(404, 422)
	text(22, 18, "Administracja", 4, fg)
	text(22, 57, "ESP32  •  TCP 49754  •  konto admin", 1, muted)
	for i, label := range []string{"Adres IP urządzenia", "Login", "Hasło"} {
		y := 94 + i*75
		id := fmt.Sprint(i)
		text(23, y, label, 0, muted)
		col := uint32(edge)
		s := fields[i]
		if i == 2 {
			s = strings.Repeat("•", len(s))
		}
		if focus == id {
			col = mint
			s += "|"
		}
		for size(s, 1) > 332 {
			s = string([]rune(s)[1:])
		}
		round(22, y+21, 360, 40, 7, col)
		round(23, y+22, 358, 38, 6, input)
		text(34, y+32, s, 1, fg)
		targets = append(targets, hit{22, y + 21, 360, 40, id})
	}
	text(22, 320, notice, 0, red)
	btn(22, 357, 114, 42, "back", "Wróć", false)
	label := "Zaloguj"
	if busy {
		label = "Łączenie…"
	}
	btn(148, 357, 234, 42, "login", label, true)
}

var names = []string{"CPU %", "RAM • użyte / całość", "CPU °C", "GPU %", "GPU °C", "VRAM", "VRAM maks.", "Moc GPU", "Maszyny VM", "Kontenery LXC", "Ukryj"}

func options(pos int) []string {
	switch pos {
	case 4, 9:
		return []string{"Błękit", "Róż", "Zieleń", "Fiolet"}
	case 10:
		return []string{"Ręcznie", "5 s", "10 s", "30 s"}
	case 11:
		return []string{"500 ms", "750 ms", "1000 ms", "1250 ms", "1500 ms", "1750 ms", "2000 ms"}
	case 16, 17:
		return []string{"Mały • 12 px", "Standard • 16 px", "Duży • 22 px"}
	case 18:
		return []string{"30 s", "2 min", "10 min"}
	case 19:
		return []string{"10%", "20%", "30%", "40%", "50%", "60%", "70%", "80%", "90%", "100%"}
	case 20:
		return []string{"Nie", "Tak"}
	}
	return names
}
func admin() {
	begin(954, 674)
	text(22, 20, "N E X U S", 3, fg)
	text(141, 22, "/  ADMINISTRACJA", 2, mint)
	right(810, 23, fields[0], 1, muted)
	btn(828, 13, 105, 34, "back", "Wyloguj", false)
	for i, s := range []string{"Wyświetlacz", "Usługa i aktualizacje", "Diagnostyka", "Sieć i UDP", "Wydajność"} {
		btn(20+184*i, 65, 177, 36, fmt.Sprint("tab", i), s, tab == i)
	}
	if tab == 0 {
		panel(20, 116, 516, 503, card)
		panel(550, 116, 384, 503, card)
		text(38, 132, "Podgląd LCD", 2, fg)
		right(517, 133, "ST7789   /   240 × 135", 0, muted)
		if len(lastFrame.pix) == 32400 {
			for i, c := range lastFrame.pix {
				box(38+2*(i%240), 164+2*(i/240), 2, 2, c)
			}
		}
		btn(38, 449, 146, 34, "flip", "PC ↔", false)
		btn(194, 449, 157, 34, "charts", []string{"Wykresy", "Sieć", "Paski"}[lastFrame.mode], false)
		btn(361, 449, 156, 34, "lcd", "Wznów LCD", false)
		text(38, 502, "Po utracie Windows przejdź na Proxmox", 1, fg)
		btn(422, 494, 95, 34, "opt20", options(20)[draft[20]-48], false)
		if len(draft) == 33 {
			label := "Dodatkowe wiersze i wykresy"
			if moreSlots {
				label = "Wróć do ustawień podstawowych"
			}
			btn(38, 542, 478, 36, "moreSlots", label, false)
			text(38, 586, "Ukryj wyłącza pozycję. LCD sam przełącza strony.", 0, muted)
		} else {
			text(38, 548, "Edycja dotyczy wybranego profilu.", 1, muted)
			text(38, 573, "Przycisk PC zmienia źródło na wyświetlaczu.", 1, muted)
		}
		btn(565, 131, 170, 35, "win", "Windows 11", host == 0)
		btn(745, 131, 174, 35, "pve", "Proxmox", host == 1)
		if moreSlots && len(draft) == 33 {
			for i := 0; i < 6; i++ {
				pos := 21 + host*6 + i
				y := 185 + i*48
				label := fmt.Sprintf("Wiersz %d", 5+i)
				if i >= 4 {
					label = fmt.Sprintf("Wykres %d", i-1)
				}
				text(568, y+5, label, 1, muted)
				btn(710, y, 209, 34, fmt.Sprint("opt", pos), options(pos)[draft[pos]-48], false)
			}
			text(568, 490, "Zostaw min. 1 wiersz i 1 wykres.", 1, muted)
		} else {
			for i, pos := range []int{16 + host, 5 * host, 5*host + 1, 5*host + 2, 5*host + 3, 4 + 5*host, 12 + host*2, 13 + host*2, 10, 11, 19, 18} {
				y := 177 + i*32
				text(568, y+5, []string{"Rozmiar fontu", "Wiersz 1", "Wiersz 2", "Wiersz 3", "Wiersz 4", "Kolor", "Wykres 1", "Wykres 2", "Zmiana ekranu", "Odświeżanie", "Jasność", "Historia"}[i], 1, muted)
				btn(710, y, 209, 28, fmt.Sprint("opt", pos), options(pos)[draft[pos]-48], false)
			}
		}
		btn(566, 570, 134, 34, "reset", "Cofnij zmiany", false)
		btn(710, 570, 209, 34, "save", "Zapisz układ", true)
	} else if tab == 4 {
		panel(20, 116, 914, 503, card)
		text(42, 138, "Wydajność ESP32", 3, fg)
		right(910, 142, "Próbkowanie co 2 s", 1, mint)
		if len(perfLines) == 0 {
			text(42, 195, "Oczekiwanie na firmware 6.1.0…", 1, muted)
		}
		for i, line := range perfLines {
			if i >= 9 {
				break
			}
			if i < 2 {
				x := 42 + i*446
				text(x, 191, strings.ReplaceAll(line, "-1 %", "…"), 2, fg)
				var pct int
				fmt.Sscanf(line, fmt.Sprintf("Core %d %%d", i), &pct)
				box(x, 228, 415, 8, edge)
				if pct > 0 && pct <= 100 {
					box(x, 228, 415*pct/100, 8, []uint32{mint, 0xbe94fa}[i])
				}
			} else {
				text(42, 257+(i-2)*32, line, 1, fg)
			}
		}
		text(42, 494, "SPI LCD", 1, fg)
		for i, m := range []string{"10", "20", "40"} {
			btn(154+i*145, 484, 133, 33, "s"+m, m+" MHz", strings.Contains(strings.Join(perfLines, " "), "SPI "+m+" MHz"))
		}
		text(42, 531, fmt.Sprintf("Windows • %s     UDP %d ms     Bez ACK %d     Ping %s", current.Transport, current.UDPms, current.UDPmiss, pingText(current)), 1, mint)
		text(42, 574, "Obciążenie rdzeni jest szacowane. Maksima dotyczą czasu od uruchomienia ESP32.", 1, muted)
	} else if tab == 3 {
		radioView()
	} else if tab == 1 {
		panel(20, 116, 914, 503, card)
		text(42, 138, "Windows 11   /   NexusMonitor", 3, fg)
		if connected {
			right(899, 142, "Agent "+current.Agent, 1, mint)
		} else {
			text(42, 596, localReason, 0, gold)
		}
		for i, v := range [][3]string{{"4", "Aktualizuj agenta", "Wgraj tę wersję EXE i zachowaj bieżący adres oraz klucz."}, {"5", "Przywróć wersję", "Zamień plik usługi z poprzednią kopią."}, {"6", "Restart usługi", "Ponownie uruchom pomiary i wysyłanie danych."}, {"new", "Pierwsza instalacja", "Skonfiguruj nową usługę przez IP i klucz agenta."}, {"ip", "Zmień IP agenta", "Ustaw adres docelowy agenta Windows."}, {"8", "Włącz autostart", "Pokaż ikonę N przy logowaniu do Windows."}, {"7", "Wyłącz autostart", "Usługa nadal będzie działać w tle."}} {
			y := 183 + i*46
			btn(42, y, 208, 36, "svc"+v[0], v[1], i == 0)
			text(268, y+9, v[2], 1, muted)
		}
		box(42, 514, 870, 1, edge)
		btn(42, 538, 208, 41, "ota", "Wgraj firmware OTA", false)
		text(268, 549, "Wybierz lokalny plik OTA.bin dla IdeaSpark z firmware 5.8 lub nowszym.", 1, muted)
	} else {
		panel(20, 116, 914, 503, card)
		text(40, 135, "Dziennik Windows", 3, fg)
		if recording {
			right(677, 139, progressLabel(int(time.Since(record.Started)/time.Second)), 1, mint)
			btn(690, 126, 218, 36, "study", "Przerwij test", false)
		} else {
			btn(500, 126, 180, 36, "barsOnly", "Paski 8 min", false)
			btn(690, 126, 218, 36, "study", "Test 7 min 30 s", true)
		}
		v := current
		if v.Sent < baseline.Sent || v.Pings < baseline.Pings {
			baseline = Status{}
		}
		if !connected {
			text(40, 175, localReason, 1, gold)
		} else {
			text(40, 175, fmt.Sprintf("Tryb  %s     Wysłane  %d     Błędy  %d     Ponowienia  %d     Ostatni TCP  %d ms", v.Transport, v.Sent-baseline.Sent, v.Failed-baseline.Failed, v.Retries-baseline.Retries, v.TCPMs), 1, mint)
		}
		text(40, 204, fmt.Sprintf("UDP  %d OK  /  %d bez ACK     UDP  %d ms     Ping  %s     Brak ICMP  %d z %d", v.UDPok-baseline.UDPok, v.UDPmiss-baseline.UDPmiss, v.UDPms, pingText(v), v.PingFails-baseline.PingFails, v.Pings-baseline.Pings), 1, fg)
		text(40, 232, fmt.Sprintf("CPU  %d ms     RAM  %d ms     GPU  %d ms     Maks. TCP od startu  %d ms", v.CPUMs, v.RAMMs, v.GPUMs, v.MaxMs), 1, muted)
		gw := "Brama bez pomiarów"
		if v.Gateway != "" {
			gw = fmt.Sprintf("Brama %s  •  braki %d z %d", v.Gateway, v.GatewayFails-baseline.GatewayFails, v.GatewaySamples-baseline.GatewaySamples)
		}
		text(40, 260, fmt.Sprintf("%s     Oba cele  %d     Tylko ESP  %d     UDP po ponowieniu  %d", gw, v.BothLost-baseline.BothLost, v.EspOnly-baseline.EspOnly, v.UDPRecovered-baseline.UDPRecovered), 1, mint)
		if !recording {
			btn(686, 557, 218, 37, "clear", "Zeruj liczniki widoku", false)
		}
		for i, s := range current.Events {
			if i > 9 {
				break
			}
			text(40, 298+i*24, s, 1, fg)
		}
		if !recording {
			btn(40, 557, 200, 37, "export", "Zapisz raport", false)
			btn(256, 557, 202, 37, "health", "Stan ESP32", false)
			btn(472, 557, 200, 37, "guests", "VM i kontenery", false)
		} else if record.BarsOnly {
			text(40, 565, "Paski przez 8 minut. Możesz zminimalizować okno.", 1, muted)
		} else {
			text(40, 565, "Etap 3 celowo zatrzymuje obraz LCD na 90 s. Dane są nadal odbierane.", 1, muted)
		}
	}
	text(22, 638, notice, 1, mint)
}

var radioCfg [3]int
var radioReady, radioTest bool
var radioInfo []string
var baseline Status

func setRadio(data string) bool {
	lines := strings.Split(data, "\n")
	h := lines[0]
	if len(h) != 5 || h[0]-48 > 2 || h[1]-48 > 9 || h[2]-48 > 1 || h[3] != ' ' || h[4]-48 > 1 {
		return false
	}
	for i := range radioCfg {
		radioCfg[i] = int(h[i] - 48)
	}
	radioReady = true
	radioTest = h[4] == '1'
	radioInfo = lines[1:]
	return true
}

var radioLabels = [][]string{{"Domyślny", "b/g/n • 20 MHz", "b/g • 20 MHz"}, {"Sterownik", "19,5 dBm", "8,5 dBm", "11 dBm", "13 dBm", "15 dBm", "17 dBm", "18,5 dBm", "19 dBm", "9,5 dBm"}, {"TCP", "UDP + TCP"}}

var editingIP, trialIP bool
var ipForm [3]string

func radioView() {
	panel(20, 116, 914, 503, card)
	text(42, 138, "Sieć  /  ESP32", 3, fg)
	if editingIP {
		text(42, 185, "Adres urządzenia • po zmianie zaloguj się na nowym IP i potwierdź w ciągu 120 s.", 1, muted)
		for i, label := range []string{"Adres IP", "Brama", "Maska podsieci"} {
			id := fmt.Sprint("addr", i)
			v := ipForm[i]
			if focus == fmt.Sprint(i) {
				v += "|"
			}
			y := 235 + 60*i
			text(42, y+8, label, 1, muted)
			btn(238, y, 365, 38, id, v, false)
		}
		btn(42, 508, 160, 40, "ipback", "Wróć", false)
		if trialIP {
			btn(225, 508, 260, 40, "ipconfirm", "Potwierdź adres IP", true)
		} else {
			btn(225, 508, 190, 40, "ipdhcp", "Testuj DHCP", false)
			btn(434, 508, 230, 40, "ipapply", "Testuj stały adres", true)
		}
		text(42, 571, "Po potwierdzeniu zaktualizuj adres w usłudze i na pozostałych hostach.", 1, muted)
		return
	}
	btn(258, 131, 207, 34, "faults", "Historia awarii", false)
	btn(481, 131, 232, 34, "cable", "USB • wybierz port COM", false)
	text(42, 417, fmt.Sprintf("USB  %s  %s     Potwierdzone pomiary  %d", current.USBPort, current.USBStatus, current.USBok), 1, mint)
	btn(727, 131, 185, 34, "readRadio", "Odczytaj z ESP32", false)
	if !radioTest {
		btn(357, 538, 203, 42, "ipread", "Adres IP ESP32", false)
	}
	btn(584, 538, 158, 42, "webstop", "WWW i hasła", false)
	btn(753, 538, 159, 42, "webtest", "Wynik testu", false)
	if !radioReady {
		text(42, 206, "Kliknij Odczytaj z ESP32, aby sprawdzić ustawienia sieci.", 1, muted)
		return
	}
	for i, v := range []string{"Tryb Wi-Fi", "Limit mocy TX", "Telemetria Windows"} {
		x := 42 + 294*i
		text(x, 192, v, 1, muted)
		btn(x, 218, 276, 40, fmt.Sprint("radio", i), radioLabels[i][radioCfg[i]], false)
	}
	for i, s := range radioInfo {
		if i > 3 {
			break
		}
		text(42, 291+i*33, s, 1, mint)
	}
	text(42, 447, "Wybór portu USB działa od razu. Przycisk poniżej dotyczy tylko zmian sieci.", 1, fg)
	text(42, 477, "Zmiany sieci potwierdź w ciągu 120 s od restartu. Najpierw kliknij Odczytaj z ESP32.", 1, muted)
	if radioTest {
		btn(42, 538, 241, 42, "confirmRadio", "Potwierdź ustawienia", true)
		btn(305, 538, 220, 42, "undoRadio", "Cofnij test", false)
	} else {
		btn(42, 538, 245, 42, "testRadio", "Testuj i uruchom ponownie", true)
	}
}
func pingText(v Status) string {
	if v.Pings == 0 {
		return "–"
	}
	if v.PingMs < 0 {
		return "timeout"
	}
	return fmt.Sprint(v.PingMs, " ms")
}
