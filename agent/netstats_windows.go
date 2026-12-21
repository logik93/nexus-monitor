package main

import (
	"context"
	"golang.org/x/sys/windows"
	"net"
)

func readNIC(n *net.Interface) (counters, error) {
	row := windows.MibIfRow2{InterfaceIndex: uint32(n.Index)}
	err := windows.GetIfEntry2Ex(0, &row)
	return counters{row.InOctets, row.OutOctets, row.InUcastPkts + row.InNUcastPkts, row.OutUcastPkts + row.OutNUcastPkts}, err
}
func networkPing(ctx context.Context, ip string) int {
	v := snapshot()
	if v.Pings == 0 {
		return -1
	}
	return v.PingMs
}
