package main

import (
	"fmt"
	"reflect"

	"g1/lib"
)

type own struct {
	lib.A
	lib.B
}
type overOwn own

type S1 struct {
	lib.Holds
	lib.Tied
}
type S2 struct {
	lib.Holds
	lib.Over
}
type S3 struct {
	lib.Holds
	lib.Two
}
type S4 struct {
	lib.Holds
	lib.OverTwo
}
type S5 struct {
	lib.Holds
	own
}
type S6 struct {
	lib.Holds
	overOwn
}
type S7 struct {
	lib.Holds
	lib.Plain
}
type S8 struct {
	lib.Holds
	lib.OverPlain
}
type S9 struct{ lib.OverPlain }

func show(name string, v any) {
	fmt.Println(name, lib.Is(v), reflect.TypeOf(v).NumMethod())
}

func main() {
	show("Tied", lib.Tied{})
	show("Over", lib.Over{})
	show("OverTwo", lib.OverTwo{})
	show("overOwn", overOwn{})
	show("S1", S1{})
	show("S2", S2{})
	show("S3", S3{})
	show("S4", S4{})
	show("S5", S5{})
	show("S6", S6{})
	show("S7", S7{})
	show("S8", S8{})
	show("S9", S9{})
	show("&S2", &S2{})
	show("&S9", &S9{})
}
