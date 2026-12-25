package main

import (
	"fmt"

	"P3RN/lib/tlib"
	"P3RN/lib/ulib"
)

type byValue struct{ tlib.V }
type byValue2 struct{ byValue }

type u5 struct{ ulib.TopV }
type u7 struct {
	ulib.Top
	tlib.V
}

// Go takes byValue's Decode, two down; Top's is four down.
type x struct {
	ulib.Top
	byValue
}

// Go takes TopV's Decode, two down; byValue2's is three down.
type y struct {
	ulib.TopV
	byValue2
}
type z struct {
	ulib.Wrapped
	byValue
}
type xp struct {
	*ulib.Top
	byValue
}
type xx struct{ x }

func show(name string, value any) {
	here := "no"
	if s, ok := value.(tlib.Sealed); ok {
		here = s.Decode()
	}
	fmt.Printf("%s: %s | %s | %s | %s\n", name, tlib.IsSealed(value), tlib.IsSealer(value), tlib.Kind(value), here)
}

func main() {
	top := ulib.New("top")
	v := tlib.V{Name: "v"}
	bv := byValue{tlib.V{Name: "bv"}}
	bv2 := byValue2{byValue{tlib.V{Name: "bv2"}}}

	show("u5", u5{ulib.TopV{V: v}})
	show("*u5", &u5{ulib.TopV{V: v}})
	show("u7", u7{top, v})
	show("*u7", &u7{top, v})
	show("x", x{top, bv})
	show("*x", &x{top, bv})
	show("y", y{ulib.TopV{V: v}, bv2})
	show("*y", &y{ulib.TopV{V: v}, bv2})
	show("z", z{ulib.Wrapped{Top: top}, bv})
	show("*z", &z{ulib.Wrapped{Top: top}, bv})
	show("xp", xp{&top, bv})
	show("*xp", &xp{&top, bv})
	show("xx", xx{x{top, bv}})
	show("*xx", &xx{x{top, bv}})
	show("top", top)
	show("*top", &top)
}
