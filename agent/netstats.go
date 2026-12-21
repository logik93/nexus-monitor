package main

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

type counters struct{ rx, tx, packetsIn, packetsOut uint64 }
type sampleNIC struct {
	counters
	index int
	at    time.Time
}

func (s sampleNIC) speed(old sampleNIC) (uint64, uint64) {
	d := s.at.Sub(old.at).Seconds()
	if d <= 0 || s.index != old.index || s.rx < old.rx || s.tx < old.tx {
		return 0, 0
	}
	return uint64(float64(s.rx-old.rx) / d), uint64(float64(s.tx-old.tx) / d)
}
func routeNIC(ip string) *net.Interface {
	sock, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(ip), Port: 49753})
	if e != nil {
		return nil
	}
	local := sock.LocalAddr().(*net.UDPAddr).IP
	sock.Close()
	list, _ := net.Interfaces()
	for i := range list {
		addrs, _ := list[i].Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.Equal(local) {
				return &list[i]
			}
		}
	}
	return nil
}
func networkPoll(ctx context.Context, c []string) {
	var old sampleNIC
	op := byte(24)
	if c[2] == "pve" {
		op = 25
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for ctx.Err() == nil {
		if nic := routeNIC(c[0]); nic != nil {
			if v, e := readNIC(nic); e == nil {
				now := sampleNIC{v, nic.Index, time.Now()}
				down, up := now.speed(old)
				if old.index == now.index {
					ping := networkPing(ctx, c[0])
					name := strings.Map(func(r rune) rune {
						if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
							return r
						}
						return '_'
					}, nic.Name)
					body := fmt.Sprintf("%d,%d,%d,%d,%d,%d,%.12s", time.Now().Unix(), down, up, v.packetsIn, v.packetsOut, ping, name)
					exchange58(ctx, c[0], c[1], op, []byte(body))
				}
				old = now
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
