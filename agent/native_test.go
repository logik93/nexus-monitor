package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestFrame(t *testing.T) {
	b := append([]byte("0134001341020303111900200000001R"), bytes.Repeat([]byte{240, 248, 0}, 135)...)
	f, e := decode(b)
	if e != nil || len(f.pix) != 32400 || f.pix[0] != 0xff0000 {
		t.Fatal(e)
	}
	for _, x := range [][]byte{b[:30], b[:len(b)-3], append(b, 1, 1, 1)} {
		if _, e = decode(x); e == nil {
			t.Fatal("invalid image accepted")
		}
	}
}

// Test that unauthenticated and incomplete sessions cannot supply a valid layout.
func TestLoginRejected(t *testing.T) {
	if _, e := (device{"127.0.0.1", "admin", "pass"}).send("/preview", nil); e == nil {
		t.Fatal("invalid device")
	}
	if _, e := (device{"192.168.1.1", "admin", ""}).send("/preview", nil); e == nil {
		t.Fatal("empty password")
	}
}
func TestWindowsLayout(t *testing.T) {
 fields[0]="192.0.2.42";defer func(){fields[0]="192.168.1.103"}()
	for i := 0; i < 120; i++ {
		current = Status{CPU: 4 + (i*79%23)%6 + int(22*math.Pow(math.Max(0, math.Sin(float64(i)*0.19)), 9)), GPU: 23, RAM: 10128 + i%34, Total: 32768, Age: 120}
		if i > 71 && i < 80 {
			current.CPU += 26
		}
		samples = append(samples, current)
	}
	current.CPU = 6
	connected = true
	save := func(name string) {
		for _, v := range targets {
			if v.x < 0 || v.y < 0 || v.x+v.w > width || v.y+v.h > height {
				t.Fatal(v)
			}
		}
		if os.Getenv("RENDER") != "1" {
			return
		}
		img := image.NewRGBA(image.Rect(0, 0, width, height))
		for i, c := range pixels {
			img.SetRGBA(i%width, i/width, color.RGBA{byte(c >> 16), byte(c >> 8), byte(c), 255})
		}
		f, e := os.Create("../../Nexus-" + name + ".png")
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		png.Encode(f, img)
	}
	compact()
	save("Monitor")
	if at(199, 380) != "admin" || at(290,380)!="usbsetup" {
		t.Fatal("missing administration")
	}
	login()
	save("Login")
	b, _ := os.ReadFile(os.Getenv("NEXUS_TEST_RLE"))
	lastFrame, _ = decode(append([]byte("0134001341020303111900200000001R"), b...))
	draft = []byte("013400134102030311190")
	for tab = 0; tab < 5; tab++ {
		if tab == 4 {
			perfLines = []string{"Core 0   34 %   (szacunek)", "Core 1   16 %   (szacunek)", "RAM wolny   134512 B    minimum   94512 B", "Największy blok   52312 B", "Rysowanie maks.   6 ms", "SPI maks.   19 ms", "Mutex danych maks.   107 us", "Przerwa obsługi UDP maks.   12 ms", "Wi-Fi   -47 dBm    LCD SPI 20 MHz"}
		}
		if tab == 3 {
			if !setRadio("101 0\nRSSI  -47 dBm    CH  6\nPHY  b/g/n     BW  20 MHz    PS  OFF\nUDP  100    Sesja  USB") {
				t.Fatal("radio")
			}
			current.USBPort = "COM5"
			current.USBStatus = "połączono"
			current.USBok = 500
		}
		admin()
		save(fmt.Sprint("Admin", tab))
		if tab == 3 && at(501, 148) != "cable" {
			t.Fatal("missing port selector")
		}
	}
}

func TestExtraSlots(t *testing.T) {
	tab = 0
	host = 0
	draft = []byte("013400134102030311190::::::::::::")
	moreSlots = true
	defer func() { moreSlots = false; host = 0 }()
	for host = 0; host < 2; host++ {
		admin()
		if at(750, 190) != fmt.Sprint("opt", 21+6*host) || at(750, 430) != fmt.Sprint("opt", 26+6*host) {
			t.Fatal(host)
		}
	}
}
