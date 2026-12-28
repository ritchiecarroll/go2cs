// The struct is another package's.
package main

import (
	"fmt"
	"reflect"

	"InlineArrayNamedTypes/wire"
)

type Conn struct {
	wire.Header
	peer wire.Addr
	last *wire.Header
}

func who(a wire.Addr) string { return "[" + a.String() + "]" }

func wires() {
	b := make([]byte, 32)
	for i := range b {
		b[i] = byte(i)
	}
	h := wire.Parse(b)
	fmt.Println(h.Src, h.Src.Is4(), who(h.Dst), h.P.Sum(), h.P, h.Tab, h.Tab[1], h.Tab[1].String())
	h.Src.Set(1, 2, 3)
	h.P.Move(1)
	h.Swap()
	a := h.Dst
	a.Set(9)
	h.Tab[0] = a
	h.Tab[1] = wire.Addr{7, 7}
	p := &h.Src
	p.Set(200)
	fmt.Println(b, h.Describe(), a)
	c := Conn{Header: *h, last: h}
	c.Src.Set(5)
	c.peer = c.Src
	c.last.Dst = c.peer
	fmt.Println(c.Src, c.Header.Src, c.peer, h.Dst, c.Describe(), c.last.Dst == c.peer, c.P.Sum())
	k := wire.Header{Src: a, Dst: c.peer, Tab: [2]wire.Addr{a, h.Src}, P: wire.Pts{{1, 2}, {3, 4}}}
	k.P.Move(10)
	fmt.Printf("%v %+v %T\n", k, *h, k.Tab)
	fmt.Println(reflect.DeepEqual(k, wire.Header{}), k.P[1].X, k.P.Sum(), reflect.TypeOf(k).Field(4).Type, reflect.TypeOf(k).Field(3).Type)
	for i, t := range k.Tab {
		fmt.Print(i, t, t.Is4(), " ")
	}
	fmt.Println()
	set := map[wire.Addr]bool{h.Dst: true}
	fmt.Println(set[c.peer], set)
}
