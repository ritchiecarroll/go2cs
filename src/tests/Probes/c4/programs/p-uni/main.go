package main

import (
	"fmt"
	"uni/lib"
	"uni/mid"
)

type Sealer interface{ seal() string }
type owner interface {
	Tell() string
	own() string
}

type T struct{ lib.A }

func (T) seal() string { return "own" }

type TP struct{ lib.A }

func (*TP) seal() string { return "own p" }

type TO struct{ lib.Only }

func (TO) seal() string { return "own" }

type TM struct{ lib.Marker }

func (TM) mark() {}

type TN struct{ lib.Num }

func (TN) num(i int) (int, error) { return -1, nil }

type TS struct{ lib.S }

func (TS) seal() string { return "own" }

type TSP struct{ *lib.S }

func (TSP) seal() string { return "own" }

type Deep struct{ T }

type Other struct{ lib.A }

func (Other) seal() int { return 5 }

type Field struct {
	lib.A
	seal string
}
type Two struct {
	lib.V
	lib.Marker
}

type G[E any] struct{ lib.A }

func (G[E]) seal() string { return "own g" }

type Def T
type DefOwn T

func (DefOwn) seal() string { return "own def" }

type Mix struct {
	lib.Marker
	mid.Sealer
}

type Plain struct{ lib.A }
type Mm struct{ mid.M }

func (Mm) seal() string { return "main" }

type Fn struct{ lib.V }

func (Fn) seal() string { return "own" }

type HasOwn struct{ lib.Has }

func (HasOwn) own() string { return "main own" }

func ask(v any) string {
	s := ""
	if x, ok := v.(Sealer); ok {
		s = x.seal()
	} else {
		s = "no"
	}
	if x, ok := v.(interface{ seal() string }); ok {
		s += "+" + x.seal()
	} else {
		s += "+no"
	}
	if x, ok := v.(lib.A); ok {
		s += "+" + x.Dec()
	}
	return s
}

func dyn(n string, v any) {
	fmt.Println(n, "dyn:", lib.Ask(v), "|", lib.AskOnly(v), "|", lib.Switch(v), "|", lib.Reflect(v), "|", mid.Ask(v), "|", ask(v))
}

func show(n string, a lib.A) {
	fmt.Println(n, "a:", lib.Call(a), "|", lib.Value(a)(), "|", lib.Expr(a), "|", lib.CallOnly(a), "|", a.Dec())
	dyn(n, a)
}

func main() {
	v := lib.V{N: "v"}
	t := T{v}
	show("T", t)
	show("*T", &t)
	f := t.seal
	fmt.Println(t.seal(), (&t).seal(), f(), T.seal(t), Sealer(t).seal(), Sealer(&t).seal())
	tp := TP{v}
	show("TP", tp)
	show("*TP", &tp)
	fmt.Println(tp.seal(), Sealer(&tp).seal())
	to := TO{v}
	fmt.Println("TO", lib.CallOnly(to), lib.CallOnly(&to), to.seal())
	dyn("TO", to)
	dyn("*TO", &to)
	fmt.Println("TM", lib.Mark(TM{v}), lib.Mark(&TM{v}))
	fmt.Println("TN", lib.CallNum(TN{v}), lib.CallNum(&TN{v}))
	show("TS", TS{lib.S{A: v}})
	show("*TS", &TS{lib.S{A: v}})
	show("TSP", TSP{&lib.S{A: v}})
	show("*TSP", &TSP{&lib.S{A: v}})
	show("Deep", Deep{t})
	show("*Deep", &Deep{t})
	fmt.Println(Deep{t}.seal(), Sealer(Deep{t}).seal())
	show("Other", Other{v})
	show("*Other", &Other{v})
	show("Field", Field{v, "f"})
	show("*Field", &Field{v, "f"})
	show("Two", Two{v, v})
	show("G", G[int]{v})
	show("*G", &G[int]{v})
	show("Def", Def(t))
	show("*Def", ptr(Def(t)))
	show("DefOwn", DefOwn(t))
	show("*DefOwn", ptr(DefOwn(t)))
	show("Plain", Plain{v})
	show("M", mid.M{A: v})
	show("*M", &mid.M{A: v})
	show("N", mid.N{M: mid.M{A: v}})
	show("Mm", Mm{mid.M{A: v}})
	show("*Mm", &Mm{mid.M{A: v}})
	fmt.Println(mid.Call(Mm{mid.M{A: v}}), mid.Call(mid.M{A: v}), mid.Call(&mid.N{}))
	show("ptrvalue", T{&lib.P{}})
	show("nested", T{T{T{v}}})
	show("Fn", Fn{v})
	show("*Fn", &Fn{v})
	var h any = HasOwn{}
	o, ok := h.(owner)
	fmt.Println(ok, o.own())
	_, ok = any(lib.Has{}).(owner)
	fmt.Println(ok)
	_, ok = any(v).(Sealer)
	fmt.Println(ok)
	_, ok = any(&v).(interface{ seal() string })
	fmt.Println(ok)
	fmt.Println(lib.AskOnly(struct{ lib.A }{v}))
	type local struct{ lib.A }
	show("local", local{v})
}

func ptr[E any](e E) *E { return &e }
