package main

import (
	"fmt"

	"P3RW/lib/wlib"
)

type text struct{}

func (text) Decode() string { return "text" }
func (text) Take() int      { return 1 }

type byValue struct{ wlib.V }

type a1 struct {
	wlib.Inner
	wlib.V
}
type w1 struct{ a1 }
type wr struct{ wlib.Inner2 }
type w2 struct {
	wr
	byValue
}
type w3 struct {
	*wlib.Inner2
	byValue
}
type w4 struct {
	wlib.Inner2
	*byValue
}
type w5[T any] struct {
	wlib.Inner2
	byValue
	t T
}
type w8 struct {
	wlib.Inner2
	wlib.DDV
}
type w10 struct {
	wlib.DDV
	byValue
}
type w11 struct {
	wlib.Middle
	byValue
}
type w12 struct {
	wlib.Inner
	byValue
}
type w13 struct {
	wlib.Inner2
	wlib.V
}
type w13Again w13

func show(name string, value any) {
	here := "no"
	if s, ok := value.(wlib.Sealed); ok {
		here = s.Decode()
	}
	fmt.Printf("%s: %s | %s | %s | %s\n", name, wlib.IsSealed(value), wlib.IsSealer(value), wlib.Kind(value), here)
}

func main() {
	v := wlib.V{Name: "v"}
	in := wlib.Inner{Decoder: text{}}
	in2 := wlib.Inner2{Inner: in}
	ddv := wlib.DDV{DV: wlib.DV{V: wlib.V{Name: "ddv"}}}
	bv := byValue{wlib.V{Name: "bv"}}
	mid := wlib.Middle{Wrap: wlib.Wrap{Plain: text{}}}

	show("w1", w1{a1{in, v}})
	show("*w1", &w1{a1{in, v}})
	show("w2", w2{wr{in2}, bv})
	show("*w2", &w2{wr{in2}, bv})
	show("w3", w3{&in2, bv})
	show("*w3", &w3{&in2, bv})
	show("w4", w4{in2, &bv})
	show("*w4", &w4{in2, &bv})
	show("w5", w5[int]{in2, bv, 1})
	show("*w5", &w5[string]{in2, bv, "s"})
	show("w8", w8{in2, ddv})
	show("*w8", &w8{in2, ddv})
	show("w10", w10{ddv, bv})
	show("*w10", &w10{ddv, bv})
	show("w11", w11{mid, bv})
	show("*w11", &w11{mid, bv})
	show("w12", w12{in, bv})
	show("*w12", &w12{in, bv})
	show("w13", w13{in2, v})
	show("*w13", &w13{in2, v})
	show("w13Again", w13Again{in2, v})
	show("*w13Again", &w13Again{in2, v})
}
