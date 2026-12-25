package main

import (
	"fmt"

	"P3RY/lib/xlib"
)

type text struct{}

func (text) Decode() string { return "text" }

type byValue struct{ xlib.V }
type deep struct{ byValue }

type x1 struct {
	xlib.Inner
	xlib.V
}
type x3 struct {
	xlib.Inner
	xlib.DV
}
type x5 struct {
	xlib.Held
	xlib.V
}
type x7 struct {
	xlib.Held
	deep
}

func show(name string, value any) {
	here := "no"
	if s, ok := value.(xlib.Sealed); ok {
		here = s.Decode()
	}
	fmt.Printf("%s: %s | %s | %s | %s\n", name, xlib.IsSealed(value), xlib.IsSealer(value), xlib.Kind(value), here)
}

func main() {
	v := xlib.V{Name: "v"}
	in := xlib.Inner{Decoder: text{}}
	h := xlib.NewHeld(text{})
	dv := xlib.DV{V: xlib.V{Name: "dv"}}
	bv := byValue{xlib.V{Name: "bv"}}

	show("x1", x1{in, v})
	show("*x1", &x1{in, v})
	show("x3", x3{in, dv})
	show("*x3", &x3{in, dv})
	show("x5", x5{h, v})
	show("*x5", &x5{h, v})
	show("x7", x7{h, deep{bv}})
	show("*x7", &x7{h, deep{bv}})
}
