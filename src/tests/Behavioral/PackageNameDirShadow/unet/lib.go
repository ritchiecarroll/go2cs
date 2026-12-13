// Package net is named for the standard library package it imports, not for its directory (unet).
// Its class is go.pkgdirshadow.unet.net_package, a member of the namespace this file declares, so a
// bare `using net = net_package;` binds to THIS class instead of the standard library's: before the
// fix both references to net.IP below failed with CS0426.
package net

import "net"

// Loopback returns the IPv4 loopback address as the standard library's net.IP.
func Loopback() net.IP {
	return net.IPv4(127, 0, 0, 1)
}

// Describe reads an address back through the standard library's methods.
func Describe(ip net.IP) string {
	if ip.IsLoopback() {
		return ip.String() + " is loopback"
	}

	return ip.String() + " is not loopback"
}
