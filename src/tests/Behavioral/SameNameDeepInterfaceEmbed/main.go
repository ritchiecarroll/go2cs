// Guards a struct whose promoted INTERFACE field, one embed down, shares the struct's own simple name:
// golang.org/x/net's ipv4 and ipv6 `PacketConn{genericOpt; dgramOpt; payloadHandler}` over
// `payloadHandler{net.PacketConn; …}`. go2cs-gen declares the promoted member `ΔPacketConn`, since a C#
// member cannot share its struct's name (CS0542), and the converter's method-set entries for the promoted
// methods called `recvᴛ.PacketConn.LocalAddr()`, which binds nothing (CS1929, all four x/net packages).
package main

import (
	"fmt"

	"SameNameDeepInterfaceEmbed/lib"
	"SameNameDeepInterfaceEmbed/shapes"
)

func main() {
	p := lib.NewPacketConn(shapes.NewPacketConn("127.0.0.1:1"))
	buf := make([]byte, 16)
	n, from, err := p.ReadFrom(buf)
	fmt.Println("deep:", p.LocalAddr(), p.Network(), p.TTL(), n, string(buf[:n]), from, err)
	fmt.Println("deep close:", p.Close())

	var v lib.PacketConn = *p
	fmt.Println("deep value:", v.LocalAddr())

	c := lib.NewConn(shapes.NewConn("127.0.0.1:2", "127.0.0.1:3"))
	var ci shapes.Conn = c
	fmt.Println("dual:", c.LocalAddr(), ci.RemoteAddr(), c.Tag(), ci.Close())

	w := lib.NewWrapper(shapes.NewPacketConn("127.0.0.1:4"))
	var wi shapes.PacketConn = w
	wv := *w
	fmt.Println("control:", wv.LocalAddr(), wi.LocalAddr())
}
