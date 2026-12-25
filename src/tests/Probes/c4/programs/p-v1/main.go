package main

import (
	"fmt"
	"v1/lib"
	"v1/lib2"
)

type X struct{ s string }

func (X) Decode() string { return "x" }

type L2 struct{ X }
type L3 struct{ L2 }
type L4 struct{ L3 }
type L5 struct{ L4 }
type A struct {
	lib2.Mid
	L3
}
type B struct {
	lib2.MidFar
	L3
}
type C struct {
	lib2.MidFar
	lib.Near
}
type WM struct{ lib2.Mid }
type D struct {
	lib.Far
	WM
}
type E struct {
	lib2.MidP
	L5
}
type F struct {
	lib2.MidFar
	*L3
}

func p(n string, d lib.Decoder, s string) { fmt.Println(n, d.Decode(), s) }

func main() {
	p("A", A{}, A{}.Decode())
	p("&A", &A{}, "")
	p("B", B{}, B{}.Decode())
	p("&B", &B{}, "")
	p("C", C{}, C{}.Decode())
	p("&C", &C{}, "")
	p("D", D{}, D{}.Decode())
	p("&D", &D{}, "")
	var e E
	p("&E", &e, e.Decode())
	f := F{L3: &L3{}}
	p("F", f, f.Decode())
	p("&F", &f, "")
}
