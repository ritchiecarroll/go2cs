package main

import (
	"fmt"

	"s6/lib"
	"s6/lib2"
)

type in struct{ lib2.A1 }
type inin struct{ in }
type own struct{}

func (own) Decode() string { return "own" }

type inOwn struct{ own }

type T1 struct {
	in
	lib2.A1
}
type T2 struct {
	lib2.A1
	lib2.BelowB
}
type T3 struct {
	lib2.BelowB
	lib2.A1
}
type T4 struct {
	*lib2.A1
	inin
}
type T5 struct {
	inOwn
	lib2.A1
}
type T6 struct {
	lib2.BelowOnly
	lib2.A1
}
type T7 struct {
	lib2.P
	in
}
type T8 struct {
	*lib2.P
	lib2.BelowB
}
type T9 struct {
	in
	below2
}
type below2 struct{ inin }
type D1 T1
type D2 T2
type D7 T7
type G[T any] struct {
	lib2.A1
	lib2.BelowB
	v T
}
type GP[T any] struct {
	lib2.P
	inOwn
	v T
}
type Tie struct {
	lib2.A1
	lib2.B
}

// Decode is own's, one level up from A1's; seal is A1's.
type Mixed struct {
	own
	in
}
type W struct{ T2 }
type WP struct{ *T7 }
type InLib struct{ lib.TwiceV }

func show(name string, v, p any) { fmt.Println(name, lib2.Try(v), lib2.Try(p)) }

func main() {
	show("T1", T1{}, &T1{})
	show("T2", T2{}, &T2{})
	show("T3", T3{}, &T3{})
	show("T4", T4{A1: &lib2.A1{}}, &T4{A1: &lib2.A1{}})
	show("T5", T5{}, &T5{})
	show("T6", T6{}, &T6{})
	show("T7", T7{}, &T7{})
	show("T8", T8{P: &lib2.P{}}, &T8{P: &lib2.P{}})
	show("T9", T9{}, &T9{})
	show("D1", D1{}, &D1{})
	show("D2", D2{}, &D2{})
	show("D7", D7{}, &D7{})
	show("G", G[int]{}, &G[int]{})
	show("GP", GP[string]{}, &GP[string]{})
	show("Tie", Tie{}, &Tie{})
	show("Mixed", Mixed{}, &Mixed{})
	show("W", W{}, &W{})
	show("WP", WP{&T7{}}, &WP{&T7{}})
	show("InLib", InLib{}, &InLib{})
	show("lib.Local", lib.Local{}, &lib.Local{})
	t := T7{}
	lib2.Try(&t)
	fmt.Println(t.P.N)
}
