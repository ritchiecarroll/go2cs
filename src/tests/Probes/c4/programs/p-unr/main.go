package main

import (
	"fmt"
	"unr/lib"
	"unr/mid"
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
	show("Field", Field{v, "f"})
	show("*Field", &Field{v, "f"})
	show("Two", Two{v, v})
	show("G", G[int]{v})
	show("*G", &G[int]{v})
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
	more(v)
	type local struct{ lib.A }
	show("local", local{v})
}

type Own struct{}

func (Own) seal() string { return "Own" }

type Beside struct {
	Own
	lib.A
}
type BesideV struct {
	Own
	lib.V
}
type Two3 struct {
	mid.M
	lib.A
}
type SealBoth struct {
	mid.Sealer
	lib.Only
}

type OwnP struct{ n int }

func (o *OwnP) seal() string { o.n++; return "OwnP" }

type BesideP struct {
	OwnP
	lib.A
}
type BesidePP struct {
	*OwnP
	lib.A
}

type GOwn[E any] struct{ e E }

func (g GOwn[E]) seal() string { return "GOwn" }

type BesideG struct {
	GOwn[int]
	lib.A
}
type OnlyB struct {
	Own
	lib.Only
}
type Other struct{ lib.A }

func (Other) seal() int { return 5 }

type Third struct {
	mid.Plain
	lib.Marker
}

func more2(v lib.V) {
	bp := BesideP{OwnP{}, v}
	show("BesideP", bp)
	show("*BesideP", &bp)
	fmt.Println(bp.seal(), Sealer(&bp).seal(), bp.n)
	bpp := BesidePP{&OwnP{}, v}
	show("BesidePP", bpp)
	show("*BesidePP", &bpp)
	fmt.Println(bpp.seal(), Sealer(bpp).seal(), Sealer(&bpp).seal(), bpp.n)
	bg := BesideG{GOwn[int]{}, v}
	show("BesideG", bg)
	show("*BesideG", &bg)
	fmt.Println(bg.seal(), Sealer(bg).seal(), Sealer(&bg).seal())
	ob := OnlyB{Own{}, v}
	dyn("OnlyB", ob)
	dyn("*OnlyB", &ob)
	fmt.Println(lib.CallOnly(ob), lib.CallOnly(&ob), Sealer(ob).seal())
	show("Other", Other{v})
	show("*Other", &Other{v})
	fmt.Println(Other{v}.seal())
	show("Def", Def(T{v}))
	show("*Def", ptr(Def(T{v})))
	show("mid.Plain", mid.Plain{A: v})
	show("*mid.Plain", &mid.Plain{A: v})
	show("Third", Third{mid.Plain{A: v}, v})
	fmt.Println(lib.Mark(Third{mid.Plain{A: v}, v}))
}

func more(v lib.V) {
	more2(v)
	b := Beside{Own{}, v}
	show("Beside", b)
	show("*Beside", &b)
	fmt.Println(b.seal(), Sealer(b).seal(), Sealer(&b).seal())
	c := BesideV{Own{}, v}
	show("BesideV", c)
	show("*BesideV", &c)
	fmt.Println(c.seal(), Sealer(c).seal(), Sealer(&c).seal())
	s := SealBoth{mid.M{A: v}, v}
	fmt.Println(mid.Call(s), mid.Call(&s), lib.CallOnly(s), lib.CallOnly(&s))
	dyn("SealBoth", s)
	dyn("*SealBoth", &s)
	w := Two3{mid.M{A: lib.V{N: "deep"}}, v}
	show("Two3", w)
	show("*Two3", &w)
	fmt.Println(mid.Call(w), mid.Call(&w))
}

func ptr[E any](e E) *E { return &e }
