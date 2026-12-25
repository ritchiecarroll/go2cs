package main

import (
	"fmt"

	"P3RT/lib/tlib"
)

type text struct{}

func (text) Decode() string { return "text" }

type own struct{ n int }
type byValue struct{ tlib.V }
type byValue2 struct{ byValue }

type top struct {
	tlib.Inner2
	byValue
}
type topV struct {
	tlib.Inner2
	tlib.V
}
type topP struct {
	*tlib.Inner2
	byValue
}
type w struct{ tlib.Inner2 }
type mid2 struct {
	w
	byValue
}

type t1 struct{ top }
type t2 struct{ *top }
type t3 struct{ t1 }
type t4[T any] struct {
	top
	t T
}
type t5 struct {
	top
	tlib.V
}
type t6 struct{ topV }
type t7 struct {
	w
	byValue
}
type t8 struct{ mid2 }
type t9 struct{ topP }
type t11 struct{ tlib.Outer }
type t12 struct {
	tlib.Outer
	byValue
}
type t13 struct {
	top
	own
}
type b14 struct {
	tlib.Inner2
	byValue2
}
type a14 struct{ b14 }
type t14 struct{ a14 }
type t15 struct {
	tlib.Below
	byValue
}
type t16 struct {
	tlib.Below
	byValue2
}
type t17 struct {
	tlib.Inner
	byValue2
}
type t1Again t1

func show(name string, value any) {
	here := "no"
	if s, ok := value.(tlib.Sealed); ok {
		here = s.Decode()
	}
	fmt.Printf("%s: %s | %s | %s | %s\n", name, tlib.IsSealed(value), tlib.IsSealer(value), tlib.Kind(value), here)
}

func main() {
	v := tlib.V{Name: "v"}
	in := tlib.Inner{Decoder: text{}}
	in2 := tlib.Inner2{Inner: in}
	bv := byValue{tlib.V{Name: "bv"}}
	bv2 := byValue2{byValue{tlib.V{Name: "bv2"}}}
	dv := tlib.DV{V: tlib.V{Name: "dv"}}
	tp := top{in2, bv}

	show("t1", t1{tp})
	show("*t1", &t1{tp})
	show("t2", t2{&tp})
	show("*t2", &t2{&tp})
	show("t3", t3{t1{tp}})
	show("*t3", &t3{t1{tp}})
	show("t4", t4[int]{tp, 1})
	show("*t4", &t4[string]{tp, "s"})
	show("t5", t5{tp, v})
	show("*t5", &t5{tp, v})
	show("t6", t6{topV{in2, v}})
	show("*t6", &t6{topV{in2, v}})
	show("t7", t7{w{in2}, bv})
	show("*t7", &t7{w{in2}, bv})
	show("t8", t8{mid2{w{in2}, bv}})
	show("*t8", &t8{mid2{w{in2}, bv}})
	show("t9", t9{topP{&in2, bv}})
	show("*t9", &t9{topP{&in2, bv}})
	show("t11", t11{tlib.Outer{Inner2: in2, DV: dv}})
	show("*t11", &t11{tlib.Outer{Inner2: in2, DV: dv}})
	show("t12", t12{tlib.Outer{Inner2: in2, DV: dv}, bv})
	show("*t12", &t12{tlib.Outer{Inner2: in2, DV: dv}, bv})
	show("t13", t13{tp, own{1}})
	show("*t13", &t13{tp, own{1}})
	show("t14", t14{a14{b14{in2, bv2}}})
	show("*t14", &t14{a14{b14{in2, bv2}}})
	show("t15", t15{tlib.Below{Inner2: in2}, bv})
	show("*t15", &t15{tlib.Below{Inner2: in2}, bv})
	show("t16", t16{tlib.Below{Inner2: in2}, bv2})
	show("*t16", &t16{tlib.Below{Inner2: in2}, bv2})
	show("t17", t17{in, bv2})
	show("*t17", &t17{in, bv2})
	show("t1Again", t1Again{tp})
	show("*t1Again", &t1Again{tp})
	show("top", tp)
	show("topV", topV{in2, v})
	show("outer", tlib.Outer{Inner2: in2, DV: dv})

	x := t1{tp}
	y := t12{tlib.Outer{Inner2: in2, DV: dv}, bv}
	fmt.Println(x.Decode(), y.Decode(), t6{topV{in2, v}}.Decode())
}
