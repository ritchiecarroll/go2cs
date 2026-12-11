// Package-name-differs-from-directory guard: unet declares `package net` and imports the standard
// library's net; ustrings declares `package strings` and imports the standard library's strings.
// Each package's own class lives one namespace segment below its directory's parent
// (go.pkgdirshadow.unet.net_package), and the converter keyed its own class by the import PATH
// (go.pkgdirshadow.unet_package), which names no class. So the check for a class that shadows an
// import target missed it, the import emitted a bare `using net = net_package;`, and C# bound that
// alias to the package's own class: CS0426 on net.IP and strings.Builder. The same shapes with the
// directory named for the package build clean.
package main

import (
	"fmt"

	unet "pkgdirshadow/unet"
	ustrings "pkgdirshadow/ustrings"
)

func main() {
	ip := unet.Loopback()
	fmt.Println(unet.Describe(ip))
	fmt.Println(len(ip), ip.To4() != nil)
	fmt.Println(ustrings.Shout("name", "differs", "from", "directory"))
}
