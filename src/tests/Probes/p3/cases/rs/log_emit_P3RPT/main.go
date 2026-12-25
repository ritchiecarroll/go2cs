package main

import (
	"fmt"

	"P3RPT/lib/qlib"
)

type own struct{ n int }
type ownDec struct{}

func (ownDec) Decode() string { return "own" }

type deep struct{ ownDec }
type mine struct{ qlib.DW }

type p1 struct {
	*qlib.V
	*qlib.DW
}
type p2 struct {
	*qlib.DV
	*qlib.W
}
type p3 struct {
	*qlib.DDV
	*qlib.DW
	*qlib.V
}
type p4 struct {
	*qlib.DV
	*qlib.DW
}
type p5 struct {
	*qlib.DV
	own
	*qlib.W
}
type p6 struct {
	*qlib.DV
	ownDec
	*qlib.DDV
}
type p7 struct {
	*qlib.DDV
	deep
	*qlib.DV
}
type p8[T any] struct {
	*qlib.V
	*qlib.DW
	t T
}
type p9 struct {
	*qlib.V
	*mine
}
type p10 struct {
	*qlib.PDV
	*qlib.DDV
}
type p1Again p1
type p11 struct {
	*qlib.DDV
	own
	*qlib.DV
}

func show(name string, value any) {
	dec, tak, both := "no", "no", "no"
	if d, ok := value.(qlib.Decoder); ok {
		dec = d.Decode()
	}
	if t, ok := value.(qlib.Taker); ok {
		tak = fmt.Sprint(t.Take())
	}
	if b, ok := value.(qlib.Both); ok {
		both = fmt.Sprint(b.Decode(), "/", b.Take())
	}
	fmt.Printf("%s: %s | %s | %s | %s | %s\n", name, dec, tak, both, qlib.IsSealed(value), qlib.Kind(value))
}

func main() {
	v := &qlib.V{Name: "v"}
	dv := &qlib.DV{V: qlib.V{Name: "dv"}}
	ddv := &qlib.DDV{DV: qlib.DV{V: qlib.V{Name: "ddvv"}}}
	w := &qlib.W{Name: "w"}
	dw := &qlib.DW{W: qlib.W{Name: "dw"}}
	pdv := &qlib.PDV{V: &qlib.V{Name: "pdvvv"}}

	show("p1", p1{v, dw})
	show("*p1", &p1{v, dw})
	show("p2", p2{dv, w})
	show("*p2", &p2{dv, w})
	show("p3", p3{ddv, dw, v})
	show("*p3", &p3{ddv, dw, v})
	show("p4", p4{dv, dw})
	show("*p4", &p4{dv, dw})
	show("p5", p5{dv, own{1}, w})
	show("*p5", &p5{dv, own{1}, w})
	show("p6", p6{dv, ownDec{}, ddv})
	show("*p6", &p6{dv, ownDec{}, ddv})
	show("p7", p7{ddv, deep{}, dv})
	show("*p7", &p7{ddv, deep{}, dv})
	show("p8", p8[int]{v, dw, 1})
	show("*p8", &p8[string]{v, dw, "s"})
	show("p9", p9{v, &mine{*dw}})
	show("*p9", &p9{v, &mine{*dw}})
	show("p10", p10{pdv, ddv})
	show("*p10", &p10{pdv, ddv})
	show("p1Again", p1Again{v, dw})
	show("*p1Again", &p1Again{v, dw})
	show("p11", p11{ddv, own{2}, dv})
	show("*p11", &p11{ddv, own{2}, dv})

	a := p1{v, dw}
	b := p5{dv, own{1}, w}
	c := p3{ddv, dw, v}
	fmt.Println(a.Decode(), a.Take(), b.Decode(), b.Take(), c.Decode(), c.Take())
	var d qlib.Decoder = a
	var t qlib.Taker = &b
	var both qlib.Both = c
	fmt.Println(d.Decode(), t.Take(), both.Decode(), both.Take())
}
