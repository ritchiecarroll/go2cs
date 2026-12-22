package main

import (
	"fmt"
	"reflect"

	"PromotedForeignDepth/lib"
)

// An embedded interface's methods rank like a struct's: X's Decode and the interface's are both one level down, so Go
// promotes neither, and the converted struct has none.
type IfaceTied struct {
	X
	lib.Decoder
}

type IfaceTiedPointer struct {
	*X
	lib.Decoder
}

type Ptr struct{ n int }

func (p *Ptr) Decode() string { p.n++; return "ptr" }

type IfaceTiedReceiver struct {
	Ptr
	lib.Decoder
}

// The interface's Decode is one level down and X's two: the interface's, for a call and for reflect.
type IfaceNearer struct {
	L2
	lib.Decoder
}

// X's is one level down and the interface's two.
type IfaceFarther struct {
	X
	WIface
}

// Both are two down.
type IfaceTiedBelow struct {
	L2
	WIface
}

type IfaceTiedInside struct{ IfaceTied }

// lib.Coded's interface is as deep as X's method below L2.
type IfaceTiedAbroad struct {
	L2
	lib.Coded
}

type IfaceNearerAbroad struct {
	LX
	lib.Coded
}

type Named struct{}

func (Named) String() string { return "named" }

// fmt finds no String on it.
type IfaceTiedString struct {
	Named
	fmt.Stringer
}

func ranked(name string, v any) {
	d, ok := v.(lib.Decoder)
	t := reflect.TypeOf(v)
	m, has := t.MethodByName("Decode")
	kind := "other"
	switch v.(type) {
	case interface{ Decode() string }:
		kind = "decoder"
	}
	fmt.Print(name, " ", ok, " ", has, " ", t.NumMethod(), " ", kind)
	if ok && has {
		r := reflect.ValueOf(v)
		fmt.Print(" ", d.Decode(), " ", r.MethodByName("Decode").Call(nil)[0], " ", r.Method(m.Index).Call(nil)[0])
	}
	fmt.Println()
}

func interfaceTies() {
	ranked("IfaceTied", IfaceTied{Decoder: impl{}})
	ranked("&IfaceTied", &IfaceTied{Decoder: impl{}})
	ranked("IfaceTiedPointer", IfaceTiedPointer{X: &X{}, Decoder: impl{}})
	ranked("&IfaceTiedReceiver", &IfaceTiedReceiver{Decoder: impl{}})
	ranked("IfaceNearer", IfaceNearer{Decoder: impl{}})
	ranked("&IfaceNearer", &IfaceNearer{Decoder: impl{}})
	ranked("IfaceFarther", IfaceFarther{WIface: WIface{impl{}}})
	ranked("&IfaceFarther", &IfaceFarther{WIface: WIface{impl{}}})
	ranked("IfaceTiedBelow", IfaceTiedBelow{WIface: WIface{impl{}}})
	ranked("IfaceTiedInside", IfaceTiedInside{IfaceTied{Decoder: impl{}}})
	ranked("IfaceTiedAbroad", IfaceTiedAbroad{Coded: lib.Coded{Decoder: impl{}}})
	ranked("IfaceNearerAbroad", IfaceNearerAbroad{Coded: lib.Coded{Decoder: impl{}}})
	ranked("lib.MixedTie", lib.MixedTie{Decoder: impl{}})
	ranked("&lib.MixedTie", &lib.MixedTie{Decoder: impl{}})
	ranked("lib.MixedNear", lib.MixedNear{Decoder: impl{}})
	ranked("&lib.MixedNear", &lib.MixedNear{Decoder: impl{}})
	fmt.Println(IfaceTiedString{}, IfaceTiedString{Stringer: Named{}})
	n := IfaceNearer{Decoder: impl{}}
	f := n.Decode
	fmt.Println(n.Decode(), f(), IfaceNearer.Decode(n), n.X.Decode())
}
