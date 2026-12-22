package main

import (
	"fmt"

	"PromotedForeignDepth/lib"
)

// A generic struct of this package has forwarders of its own for another package's methods, and says their depth as any
// other struct does: the struct itself, one that embeds it, and one that ranks it against a deeper method.

type GBox[T any] struct {
	lib.BNear
	v T
}

type GTwice[K comparable, V any] struct {
	GNear[V]
	k K
}

type GLocal[T any] struct {
	LX
	GNear[T]
}

type BoxOverGenericBox struct {
	lib.BFar
	GBox[int]
}

// Two methods five levels down: Go promotes neither.
type TiedTwice struct {
	lib.Far
	GTwice[string, int]
}

type GenericOverFar[T any] struct {
	lib.Far
	GNear[T]
}

// An embedded interface ranks in a generic struct as it does in any other: it ties with lib.Direct's method, and it is
// nearer than lib.Near's.
type GIfaceTied[T any] struct {
	lib.Direct
	lib.Decoder
	v T
}

type GIfaceNearer[T any] struct {
	lib.Near
	lib.Decoder
	v T
}

type OverGIfaceTied struct{ GIfaceTied[int] }

func inside[T any](v T) {
	g := GenericOverFar[T]{GNear: GNear[T]{v: v}}
	show("inside", g, g.Decode())
	show("&inside", &g, g.Decode())
}

func generics() {
	show("GNear", GNear[int]{}, GNear[int]{}.Decode())
	var gb GBox[string]
	show("&GBox", &gb, gb.Decode())
	_, isDecoder := any(gb).(lib.Decoder)
	fmt.Println("GBox by value is a Decoder:", isDecoder)
	show("GTwice", GTwice[string, int]{}, GTwice[string, int]{}.Decode())
	show("GLocal", GLocal[int]{}, GLocal[int]{}.Decode())
	var bg BoxOverGenericBox
	show("&BoxOverGenericBox", &bg, bg.Decode())
	_, isDecoder = any(TiedTwice{}).(lib.Decoder)
	fmt.Println("TiedTwice is a Decoder:", isDecoder)
	show("GenericOverFar", GenericOverFar[bool]{}, GenericOverFar[bool]{}.Decode())
	inside("s")
	inside(lib.Near{})
	ranked("GIfaceTied", GIfaceTied[int]{Decoder: impl{}})
	ranked("&GIfaceTied", &GIfaceTied[string]{Decoder: impl{}})
	ranked("OverGIfaceTied", OverGIfaceTied{GIfaceTied[int]{Decoder: impl{}}})
	ranked("GIfaceNearer", GIfaceNearer[int]{Decoder: impl{}})
	ranked("&GIfaceNearer", &GIfaceNearer[int]{Decoder: impl{}})
}
