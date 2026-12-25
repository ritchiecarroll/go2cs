package main

import (
	"fmt"
	"net"

	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

func main() {
	c, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer c.Close()
	p := ipv4.NewPacketConn(c)
	lo, _ := net.InterfaceByName("lo")
	fmt.Println("ttl", p.SetMulticastTTL(2))
	fmt.Println("join", p.JoinGroup(lo, &net.UDPAddr{IP: net.IPv4(239, 1, 2, 3)}))
	fmt.Println("leave", p.LeaveGroup(lo, &net.UDPAddr{IP: net.IPv4(239, 1, 2, 3)}))
	c6, err := net.ListenPacket("udp6", "[::1]:0")
	if err != nil {
		fmt.Println("no ipv6")
		return
	}
	p6 := ipv6.NewPacketConn(c6)
	fmt.Println("join6", p6.JoinGroup(lo, &net.UDPAddr{IP: net.ParseIP("ff02::1234")}))
}
