package main

import (
	"fmt"

	"P3RX/lib/xlib"
)

type text struct{}

func (text) Decode() string { return "text" }

type byValue struct{ xlib.V }
type deep struct{ byValue }

type x1 struct {
	xlib.Inner
	xlib.V
}
type x2 struct {
	xlib.Inner2
	xlib.DV
}
type x3 struct {
	xlib.Inner
	xlib.DV
}
type x5 struct {
	xlib.Held
	xlib.V
}
type x6 struct {
	xlib.Held
	xlib.DV
}
type x7 struct {
	xlib.Held
	deep
}
type x8 struct {
	xlib.Held
	byValue
}
type x9 struct {
	xlib.Inner2
	byValue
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
	in2 := xlib.Inner2{Inner: in}
	h := xlib.NewHeld(text{})
	dv := xlib.DV{V: xlib.V{Name: "dv"}}
	bv := byValue{xlib.V{Name: "bv"}}

	show("x1", x1{in, v})
	show("*x1", &x1{in, v})
	show("x2", x2{in2, dv})
	show("*x2", &x2{in2, dv})
	show("x3", x3{in, dv})
	show("*x3", &x3{in, dv})
	show("x5", x5{h, v})
	show("*x5", &x5{h, v})
	show("x6", x6{h, dv})
	show("*x6", &x6{h, dv})
	show("x7", x7{h, deep{bv}})
	show("*x7", &x7{h, deep{bv}})
	show("x8", x8{h, bv})
	show("*x8", &x8{h, bv})
	show("x9", x9{in2, bv})
	show("*x9", &x9{in2, bv})
}
