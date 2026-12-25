package main

import (
	"fmt"

	"P3RC/lib/slib"
)

type named struct{}

func (named) Decode() string { return "named" }

type n1 struct{ named }
type n2 struct{ n1 }
type n3 struct{ n2 }
type taker struct{}

func (taker) Take() int { return 7 }

type t1 struct{ taker }
type byValue struct{ slib.V }
type deep struct{ byValue }

type p1 struct {
	slib.Wrap
	named
}
type p2 struct {
	slib.Wrap
	n1
}
type p3 struct {
	slib.Wrap
	n2
}
type p4 struct {
	slib.Middle
	n1
}
type p5 struct {
	slib.Middle
	n2
}
type p6 struct {
	slib.Middle
	n3
}
type p7 struct {
	slib.Third
	n3
}
type p8 struct {
	slib.Third
	n2
}
type p9 struct {
	slib.Middle
	slib.V
}
type p10 struct {
	slib.Middle
	taker
}
type p11 struct {
	slib.Wrap
	t1
}
type p12 struct {
	slib.Middle
	t1
}
type p13 struct{ slib.Third }
type p6Again p6
type gp[T any] struct {
	slib.Middle
	n3
	t T
}

type s1 struct{ slib.SWrap }
type s2 struct{ slib.SMiddle }
type s3 struct {
	slib.SWrap
	named
}
type s4 struct {
	slib.SWrap
	n1
}
type s5 struct {
	slib.SMiddle
	n1
}
type s6 struct {
	slib.SMiddle
	n2
}
type s7 struct {
	slib.SWrap
	slib.V
}
type s8 struct {
	slib.SMiddle
	byValue
}
type s9 struct {
	slib.SWrap
	byValue
}
type s10 struct {
	slib.SWrap
	deep
}
type s10Again s10
type s5Again s5
type gs[T any] struct {
	slib.SWrap
	deep
	t T
}
type gs5[T any] struct {
	slib.SMiddle
	n1
	t T
}

func show(name string, value any) {
	here := "no"
	if p, ok := value.(slib.Plain); ok {
		here = p.Decode()
	}
	if s, ok := value.(slib.Sealed); ok {
		here += " sealed " + s.Decode()
	}
	fmt.Printf("%s: %s | %s | %s | %s | %s\n", name, slib.IsSealed(value), slib.IsSealer(value), slib.IsPlain(value), slib.Kind(value), here)
}

func main() {
	w := slib.Wrap{Plain: slib.V{Name: "in"}}
	mid := slib.Middle{Wrap: w}
	third := slib.Third{Middle: mid}
	sw := slib.SWrap{Sealed: slib.V{Name: "i"}}
	sm := slib.SMiddle{SWrap: sw}
	bv := byValue{slib.V{Name: "bv"}}

	show("p1", p1{Wrap: w})
	show("*p1", &p1{Wrap: w})
	show("p2", p2{Wrap: w})
	show("*p2", &p2{Wrap: w})
	show("p3", p3{Wrap: w})
	show("*p3", &p3{Wrap: w})
	show("p4", p4{Middle: mid})
	show("*p4", &p4{Middle: mid})
	show("p5", p5{Middle: mid})
	show("*p5", &p5{Middle: mid})
	show("p6", p6{Middle: mid})
	show("*p6", &p6{Middle: mid})
	show("p7", p7{Third: third})
	show("*p7", &p7{Third: third})
	show("p8", p8{Third: third})
	show("*p8", &p8{Third: third})
	show("p9", p9{mid, slib.V{Name: "direct"}})
	show("*p9", &p9{mid, slib.V{Name: "direct"}})
	show("p10", p10{Middle: mid})
	show("*p10", &p10{Middle: mid})
	show("p11", p11{Wrap: w})
	show("*p11", &p11{Wrap: w})
	show("p12", p12{Middle: mid})
	show("*p12", &p12{Middle: mid})
	show("p13", p13{third})
	show("*p13", &p13{third})
	show("p6Again", p6Again{Middle: mid})
	show("*p6Again", &p6Again{Middle: mid})
	show("gp", gp[int]{Middle: mid})
	show("*gp", &gp[string]{Middle: mid})
	fmt.Println(p1{Wrap: w}.Decode(), p3{Wrap: w}.Decode(), p4{Middle: mid}.Decode(), p6{Middle: mid}.Decode(), p8{Third: third}.Decode(), p10{Middle: mid}.Take(), p11{Wrap: w}.Take())

	show("s1", s1{sw})
	show("*s1", &s1{sw})
	show("s2", s2{sm})
	show("*s2", &s2{sm})
	show("s3", s3{SWrap: sw})
	show("*s3", &s3{SWrap: sw})
	show("s4", s4{SWrap: sw})
	show("*s4", &s4{SWrap: sw})
	show("s5", s5{SMiddle: sm})
	show("*s5", &s5{SMiddle: sm})
	show("s6", s6{SMiddle: sm})
	show("*s6", &s6{SMiddle: sm})
	show("s7", s7{sw, slib.V{Name: "direct"}})
	show("*s7", &s7{sw, slib.V{Name: "direct"}})
	show("s8", s8{sm, bv})
	show("*s8", &s8{sm, bv})
	show("s9", s9{sw, bv})
	show("*s9", &s9{sw, bv})
	show("s10", s10{sw, deep{bv}})
	show("*s10", &s10{sw, deep{bv}})
	show("s10Again", s10Again{sw, deep{bv}})
	show("*s10Again", &s10Again{sw, deep{bv}})
	show("s5Again", s5Again{SMiddle: sm})
	show("gs", gs[int]{SWrap: sw, deep: deep{bv}})
	show("*gs", &gs[string]{SWrap: sw, deep: deep{bv}})
	show("gs5", gs5[int]{SMiddle: sm})
	show("*gs5", &gs5[string]{SMiddle: sm})
	show("SWrap", sw)
	show("*SMiddle", &sm)
	show("Wrap", w)
	show("Third", third)
}
