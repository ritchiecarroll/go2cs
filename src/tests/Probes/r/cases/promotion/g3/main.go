package main

import (
	"fmt"
	"reflect"

	"g3/lib"
)

type C struct{ s string }

func (C) Decode() string { return "C" }

type inC struct{ C }
type ownFields struct{ Decode int }
type ownOver ownFields

type S1 struct {
	lib.Fields
	C
}
type S2 struct {
	lib.Over
	C
}
type S3 struct {
	lib.OverHidden
	C
}
type S6 struct {
	lib.OverBelow
	C
}
type S7 struct {
	ownOver
	C
}
type S8 struct {
	lib.Below
	inC
}

func show(name string, v any) {
	_, ok := v.(lib.Decoder)
	fmt.Println(name, ok, reflect.TypeOf(v).NumMethod())
}

func main() {
	show("S1", S1{})
	show("S2", S2{})
	show("S3", S3{})
	show("S6", S6{})
	show("S7", S7{})
	show("S8", S8{})
	show("&S2", &S2{})
}

// Deeper than C's method, so C's is promoted; and a tie two levels down.
type S9 struct {
	lib.OverBelow
	inC
}
type S10 struct{ S6 }
type S11 struct {
	inOver
	inC
}
type inOver struct{ lib.OverHidden }

func init() {
	show("S9", S9{})
	show("S10", S10{})
	show("S11", S11{})
	show("&S11", &S11{})
	fmt.Println(S6{}.OverBelow.Decode, S2{}.Over.Decode)
}
