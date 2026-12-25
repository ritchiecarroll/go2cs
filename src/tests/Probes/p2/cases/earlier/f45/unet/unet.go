package net

import "net"

func Loopback() net.IP { return net.IPv4(127, 0, 0, 1) }
