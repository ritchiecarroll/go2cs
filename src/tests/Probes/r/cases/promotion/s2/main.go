package main

import (
	"fmt"
	"reflect"

	"s2/lib"
)

type V1 struct{ lib.V }
type V2 struct{ V1 }
type P1 struct{ lib.P }
type P2 struct{ P1 }
type B1 struct{ lib.Box }
type B2 struct{ B1 }
type B3 struct{ B2 }
type BP struct{ *lib.Box }
type BPP struct{ BP }
type own struct{ S string }

func (o *own) Decode() string { last = &o.S; return "own" }

var last *string

type O1 struct{ own }
type O2 struct{ O1 }
type G1[T any] struct {
	lib.V
	X T
}
type G2[T any] struct {
	lib.P
	X T
}
type G3[T any] struct {
	own
	X T
}
type G4[T any] struct {
	V1
	X T
}
type G5 struct{ G1[int] }
type G6 struct{ lib.G[int] }

func show[T any](name string, v T) {
	fmt.Println(name, lib.IsDecoder(v), lib.IsDecoder(&v), reflect.TypeOf(v).NumMethod(), reflect.TypeOf(&v).NumMethod())
}

func main() {
	show("V1", V1{})
	show("V2", V2{})
	show("P1", P1{})
	show("P2", P2{})
	show("B1", B1{})
	show("B2", B2{})
	show("B3", B3{})
	show("BP", BP{&lib.Box{}})
	show("BPP", BPP{BP{&lib.Box{}}})
	show("O1", O1{})
	show("O2", O2{})
	show("G1", G1[int]{})
	show("G2", G2[int]{})
	show("G3", G3[int]{})
	show("G4", G4[int]{})
	show("G5", G5{})
	show("G6", G6{})
	show("lib.G", lib.G[int]{})
	var b B2
	fmt.Println(b.Decode())
}
