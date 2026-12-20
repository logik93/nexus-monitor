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
	b := append([]byte("0134001341020303111900100000001R"), bytes.Repeat([]byte{240, 248, 0}, 135)...)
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
	if at(199, 380) != "admin" {
		t.Fatal("missing administration")
	}
	login()
	save("Login")
	b, _ := os.ReadFile("../../2.rle")
	lastFrame, _ = decode(append([]byte("0134001341020303111900100000001R"), b...))
	draft = []byte("013400134102030311190")
	for tab = 0; tab < 3; tab++ {
		admin()
		save(fmt.Sprint("Admin", tab))
	}
}
