package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"testing"
	"time"
)

func TestLossExperiment(t *testing.T) {
	if os.Getenv("LOSS_TEST") != "1" {
		t.Skip("requires isolated loopback UDP")
	}
	l, e := net.ListenPacket("udp4", "127.0.0.1:49753")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	go func() {
		var b [81]byte
		for i := 0; i < 2; i++ {
			l.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, a, e := l.ReadFrom(b[:])
			if e != nil || n != 80 {
				return
			}
			if i == 0 {
				continue
			}
			binary.LittleEndian.PutUint32(b[12:], 500)
			l.WriteTo(append(b[:16], mac("demo", b[:16])...), a)
		}
	}()
	d := datagram{}
	defer d.close()
	d.offer("0102030405060708")
	start := time.Now()
	n := d.try([]string{"127.0.0.1", "demo"}, "1,2,-1,3,4,5,6,7,8")
	if n != 500 || d.seq != 2 || d.token == nil || !d.next.IsZero() {
		t.Fatal("failed to survive one lost ACK")
	}
	fmt.Printf("ACK rate=%d elapsed=%v HTTP cooldown=%v\n", n, time.Since(start), !d.next.IsZero())
}

func TestStudy(t *testing.T) {
	oldTab := tab
	defer func() { tab = oldTab; record = experiment{}; recording = false }()
	tab = 2
	recording = false
	admin()
	if at(525, 144) != "barsOnly" || at(778, 144) != "study" {
		t.Fatal("missing test buttons")
	}
	for _, steady := range []bool{false, true} {
		recording = true
		record = experiment{Started: time.Now(), BarsOnly: steady}
		for i := 0; i <= record.duration()*2; i++ {
			record.sample(record.Started.Add(time.Duration(i)*500*time.Millisecond), Status{Sent: i}, true)
			if progressLabel(i/2) == "" {
				t.Fatal("empty progress")
			}
		}
		if len(record.Series) != record.duration()+1 {
			t.Fatal(len(record.Series))
		}
		admin()
		if at(778, 144) != "study" || at(525, 144) == "barsOnly" {
			t.Fatal("recording controls")
		}
	}
}
