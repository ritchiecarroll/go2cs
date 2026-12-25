// A type's own method m beside another package's m, promoted from below an unexported embed.
package main

import (
	"fmt"
	"reflect"

	"pe2/lib"
	"pe2/third"
)

type mainM interface{ m() string }

type T struct {
	lib.Outer
	tag string
}

func (t T) m() string { return "main.m(" + t.tag + ")" }

type Plain struct{ lib.Outer }

type TP struct{ lib.Outer }

func (t *TP) m() string { return "main.(*TP).m" }

type T3 struct{ third.Outer }

func (T3) m() string { return "main.T3.m" }

type Plain3 struct{ third.Outer }

type TW struct{ third.WithOwn }

type Amb struct {
	lib.Outer
	lib.Other
}

type AmbOwn struct {
	lib.Outer
	lib.Other
}

func (AmbOwn) m() string   { return "main.AmbOwn.m" }
func (AmbOwn) Pub() string { return "main.AmbOwn.Pub" }

type Shallow struct {
	lib.Outer
	lib.I
}

type PtrEmbed struct{ *lib.Outer }

func (PtrEmbed) m() string { return "main.PtrEmbed.m" }

type Wrapped struct{ T }

type OwnPub struct{ lib.Outer }

func (OwnPub) Pub() string { return "main.OwnPub.Pub" }

func values() []any {
	t := T{lib.NewOuter("t"), "tag"}
	tp := TP{lib.NewOuter("tp")}
	o := lib.NewOuter("pe")
	return []any{
		t, &t, Plain{lib.NewOuter("plain")}, &Plain{lib.NewOuter("pplain")}, tp, &tp, T3{third.NewOuter("t3")}, &T3{third.NewOuter("pt3")}, Plain3{third.NewOuter("p3")},
		TW{third.NewWithOwn("tw")}, Amb{lib.NewOuter("a1"), lib.NewOther("a2")}, AmbOwn{lib.NewOuter("o1"), lib.NewOther("o2")}, &AmbOwn{lib.NewOuter("o3"), lib.NewOther("o4")},
		Shallow{lib.NewOuter("deep"), lib.New("shallow")}, PtrEmbed{&o}, &PtrEmbed{&o}, Wrapped{t}, &Wrapped{t}, OwnPub{lib.NewOuter("op")},
		lib.NewOuter("outer"), third.NewOuter("touter"), third.NewWithOwn("town"), lib.New("impl"), 7,
	}
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func each(f func(v any) string) string {
	r := ""
	for _, v := range values() {
		r += f(v) + ";"
	}
	return r
}

func u0001() string {
	return each(func(v any) string {
		i, ok := v.(lib.I)
		if !ok {
			return fmt.Sprint("no ", lib.IsI(v))
		}
		return lib.CallM(i) + " " + i.Pub()
	})
}

func u0002() string {
	return each(func(v any) string {
		m, ok := v.(mainM)
		if !ok {
			return "no"
		}
		return m.m()
	})
}

func u0003() string { return each(lib.Ask) }

func u0004() string { return each(third.AskThird) }

func u0005() string {
	return each(func(v any) string {
		switch x := v.(type) {
		case mainM:
			return "main:" + x.m()
		case lib.I:
			return "lib:" + lib.CallM(x)
		case lib.OnlyM:
			return "onlym"
		}
		return "-"
	})
}

func u0006() string {
	t := T{lib.NewOuter("t"), "tag"}
	var i lib.I = t
	var pi lib.I = &t
	conv := lib.I(t)
	var own mainM = t
	t.tag = "later"
	t.Outer = lib.NewOuter("later")
	list := []lib.I{t, &t, Plain{lib.NewOuter("p")}, lib.NewOuter("o"), T3{third.NewOuter("t3")}}
	r := ""
	for _, x := range list {
		r += lib.CallM(x) + ","
	}
	give := func() lib.I { return t }
	m := map[string]lib.I{"k": t}
	return fmt.Sprint(lib.CallM(i), " ", lib.CallM(pi), " ", lib.CallM(conv), " ", own.m(), " ", t.m(), " ", (&t).m(), " ", t.Pub(), " ", t.Outer.Pub(), " ", r, lib.CallM(give()), " ", lib.CallM(m["k"]))
}

func u0007() string {
	tp := TP{lib.NewOuter("tp")}
	t3 := T3{third.NewOuter("t3")}
	tw := TW{third.NewWithOwn("tw")}
	pe := PtrEmbed{}
	w := Wrapped{T{lib.NewOuter("w"), "wtag"}}
	var a lib.I = tp
	var b lib.I = &tp
	var c lib.I = t3
	var d lib.I = tw
	var e lib.I = w
	_, peIs := any(pe).(lib.I)
	_, valueOwn := any(tp).(mainM)
	_, ptrOwn := any(&tp).(mainM)
	return fmt.Sprint(lib.CallM(a), " ", lib.CallM(b), " ", tp.m(), " ", lib.CallM(c), " ", t3.m(), " ", lib.CallM(d), " ", third.AskThird(tw), " ", lib.CallM(e), " ", w.m(), " ", peIs, valueOwn, ptrOwn, " ", pe.m())
}

func u0008() string {
	amb := Amb{lib.NewOuter("a1"), lib.NewOther("a2")}
	own := AmbOwn{lib.NewOuter("o1"), lib.NewOther("o2")}
	sh := Shallow{lib.NewOuter("deep"), lib.New("shallow")}
	_, a := any(amb).(lib.I)
	_, b := any(&amb).(lib.I)
	_, c := any(amb).(lib.OnlyM)
	_, d := any(own).(lib.I)
	_, e := any(own).(lib.OnlyM)
	_, f := any(own).(mainM)
	_, g := any(own).(interface{ Pub() string })
	var s lib.I = sh
	return fmt.Sprint(a, b, c, d, e, f, g, " ", lib.CallM(s), " ", s.Pub(), " ", sh.Pub(), " ", amb.Outer.Pub(), " ", own.m(), " ", own.Pub())
}

func u0009() string {
	r := ""
	iType := reflect.TypeFor[lib.I]()
	mType := reflect.TypeFor[mainM]()
	for _, v := range []any{T{}, &T{}, Plain{}, TP{}, &TP{}, T3{}, Amb{}, AmbOwn{}, Shallow{}, OwnPub{}, lib.Outer{}} {
		t := reflect.TypeOf(v)
		names := ""
		for i := range t.NumMethod() {
			names += t.Method(i).Name + ","
		}
		r += fmt.Sprint(t, ":", t.NumMethod(), names, t.Implements(iType), t.Implements(mType), " ")
	}
	return r + fmt.Sprint(iType.NumMethod(), iType.Method(0).Name, iType.Method(1).Name, iType.Method(1).PkgPath, " ", mType.Method(0).PkgPath)
}

func u0010() string {
	op := OwnPub{lib.NewOuter("op")}
	var i lib.I = op
	f := T.m
	g := T{lib.NewOuter("mv"), "mv"}.m
	var k lib.I = T{lib.NewOuter("iface"), "iface"}
	h := k.Pub
	nilT := T{}
	_, nilIs := any(nilT).(lib.I)
	r := ""
	func() {
		defer func() { r = fmt.Sprint(recover()) }()
		lib.CallM(nilT)
	}()
	return fmt.Sprint(i.Pub(), " ", lib.CallM(i), " ", f(T{tag: "expr"}), " ", g(), " ", h(), " ", nilIs, " ", r)
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
}
