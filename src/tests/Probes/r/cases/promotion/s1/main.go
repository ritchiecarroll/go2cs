package main

import (
	"fmt"
	"reflect"

	"s1/lib"
	"s1/lib2"
)

type W1 struct{ lib2.V }
type W2 struct{ W1 }
type W3 struct{ W2 }
type L1 struct{ lib.One }
type L2 struct{ L1 }
type Q1 struct{ lib2.P }
type Q2 struct{ Q1 }
type Q3 struct{ Q2 }
type R1 struct{ *lib2.P }
type R2 struct{ R1 }
type G[T any] struct {
	lib2.V
	X T
}
type GP[T any] struct {
	*lib2.P
	X T
}
type GQ[T any] struct {
	Q1
	X T
}

func show[T any](name string, v T) {
	fmt.Println(name, lib2.IsSealed(v), lib2.IsSealed(&v), reflect.TypeOf(v).NumMethod(), reflect.TypeOf(&v).NumMethod())
}

func main() {
	show("lib.One", lib.One{})
	show("lib.Two", lib.Two{})
	show("lib.Ptr", lib.Ptr{V: &lib2.V{}})
	show("lib.PtrP", lib.PtrP{P: &lib2.P{}})
	show("lib.ValP", lib.ValP{})
	show("lib.Dup", lib.Dup{})
	show("lib.Gen", lib.Gen[int]{})
	show("W1", W1{})
	show("W2", W2{})
	show("W3", W3{})
	show("L1", L1{})
	show("L2", L2{})
	show("Q1", Q1{})
	show("Q2", Q2{})
	show("Q3", Q3{})
	show("R1", R1{&lib2.P{}})
	show("R2", R2{R1{&lib2.P{}}})
	show("G", G[int]{})
	show("GP", GP[int]{P: &lib2.P{}})
	show("GQ", GQ[string]{})
	m, ok := reflect.TypeOf(&Q2{}).MethodByName("Decode")
	fmt.Println(m.Name, ok)
}
