package main

import (
	"bytes"
	"fmt"
	"io"

	"ForeignAliasPointerEmbed/impl"
	"ForeignAliasPointerEmbed/mid"
)

// Pointer embeds through an alias ANOTHER package declares (mid re-exports impl's structs), and a value one.
type WM struct{ *mid.IP }

type WMB struct{ *mid.IB }

type WMV struct{ mid.IP }

// An alias of an alias: the field is IP2.
type IP2 = IP

type WA struct{ *IP2 }

// A standard library struct's alias.
type BB = bytes.Buffer

type WS struct{ *BB }

// Near miss: IP here is a NAMED field, spelled as the embed would be, and promotes nothing. The struct's
// methods are the embedded Box's.
type WN struct {
	IP *IP
	*impl.Box[int]
}

func reexportArm() {
	wm := WM{&mid.IP{N: 1}}
	var g Getter = wm
	var s Setter = wm
	var v Valer = wm
	s.Set(11)
	fmt.Println(g.Get(), v.Val(), wm.Get(), wm.IP.N)

	wmb := WMB{&mid.IB{V: 2}}
	g, s, v = wmb, wmb, wmb
	s.Set(12)
	fmt.Println(g.Get(), v.Val(), wmb.Get(), wmb.IB.V)

	wmv := &WMV{}
	g, s, v = wmv, wmv, wmv
	s.Set(13)
	fmt.Println(g.Get(), v.Val(), wmv.Get(), wmv.IP.N)

	wa := WA{&IP2{N: 3}}
	g, s, v = wa, wa, wa
	s.Set(14)
	fmt.Println(g.Get(), v.Val(), wa.Get(), wa.IP2.N)

	ws := WS{&BB{}}
	var w io.Writer = ws
	n, err := w.Write([]byte("abc"))
	fmt.Println(n, err, ws.Len(), ws.String())

	wn := WN{&IP{N: 4}, &impl.Box[int]{V: 5}}
	g, s = wn, wn
	s.Set(15)
	fmt.Println(g.Get(), wn.Get(), wn.IP.N)
}
