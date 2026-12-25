package main

import (
	"em/lib"
	"em/mid"
	"fmt"
)

type a1 struct{ lib.PGen[string] }
type a2 struct{ mid.GTwice[int] }
type fseal struct{ seal int }
type a3 struct {
	lib.V
	fseal
}
type a4 struct {
	lib.PGen[string]
	fseal
}
type dec struct{}

func (dec) Decode() string { return "dec" }

type low struct{ dec }
type a5 struct {
	low
	lib.PGen[string]
}
type a6 struct {
	lib.Counter
	low
}
type a7 struct {
	low
	lib.Holder
}
type a8 struct {
	low
	lib.Gen[int]
}
type a9 struct {
	low
	*lib.Holder
}

func main() {
	c := &lib.Counter{Count: 1}
	h := lib.NewHolder("h")
	show := func(n string, v any) { fmt.Println(n, lib.Ask(v)) }
	show("a1", a1{lib.PGen[string]{Counter: c}})
	show("a1p", &a1{lib.PGen[string]{Counter: c}})
	show("a2", a2{mid.GTwice[int]{Counter: c}})
	show("a2p", &a2{mid.GTwice[int]{Counter: c}})
	show("a3", a3{V: lib.V{Name: "a3"}})
	show("a4", a4{PGen: lib.PGen[string]{Counter: c}})
	show("a5", a5{PGen: lib.PGen[string]{Counter: c}})
	show("a6", a6{})
	show("a6p", &a6{})
	show("a7", a7{Holder: h})
	show("a8", a8{})
	show("a9", a9{Holder: &h})
}
