// An interface of another package, with an unexported method, below a struct field of the interface's own name.
package main

import (
	"fmt"
	"reflect"

	"pe1/embedded"
	"pe1/lib"
	"pe1/trace"
)

type Sealed struct{ lib.Sealed }

type Doc struct {
	Sealed
	title string
}

type PDoc struct{ *Sealed }

type Deep struct{ Doc }

type Deeper struct {
	*Deep
	n int
}

type FieldName struct {
	Doc
	Name string
}

type MethodName struct{ Doc }

func (MethodName) Name() string { return "own name" }

type FieldSealed struct {
	Doc
	Sealed int
}

type MethodSealed struct{ Doc }

func (MethodSealed) Sealed() string { return "a method named Sealed" }

type Direct struct {
	lib.Sealed
	extra int
}

type Box[T any] struct{ v T }

func (b Box[T]) Get() T       { return b.v }
func (b *Box[T]) Put(v T)     { b.v = v }
func (b Box[T]) Kind() string { return fmt.Sprintf("box of %T", b.v) }

type Gen[T any] struct {
	Doc
	Box[T]
}

type GenDirect[T any] struct {
	lib.Sealed
	Box[T]
}

type getter[T any] interface {
	lib.Sealed
	Get() T
}

type spanWrapper struct {
	trace.Span
	events int
}

type markerOnly struct{ embedded.Span }

type twoMarkers struct {
	embedded.Span
	embedded.Tracer
	n int
}

func doc(n string) Doc { return Doc{Sealed{lib.Base{N: n}}, "t"} }

func values() []any {
	d := doc("d")
	pd := doc("pd")
	in := Sealed{lib.Base{N: "in"}}
	deep := Deep{doc("deep")}
	return []any{
		Sealed{lib.Base{N: "s"}}, &Sealed{&lib.PBase{N: "ps"}}, d, &pd, PDoc{&in}, &PDoc{&in}, deep, &deep, Deeper{&deep, 1}, &Deeper{&deep, 2},
		FieldName{doc("fn"), "field"}, MethodName{doc("mn")}, &MethodName{doc("pmn")}, FieldSealed{doc("fs"), 3}, MethodSealed{doc("ms")},
		Direct{lib.Base{N: "direct"}, 1}, Gen[int]{doc("gen"), Box[int]{7}}, &Gen[string]{doc("pgen"), Box[string]{"x"}}, GenDirect[int]{lib.Base{N: "gd"}, Box[int]{8}},
		lib.Base{N: "base"}, lib.PBase{N: "pbase"}, &lib.PBase{N: "ptr"}, 5, nil,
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
		s, ok := v.(lib.Sealed)
		if !ok {
			return fmt.Sprint("no ", lib.Is(v))
		}
		return fmt.Sprint(s.Name(), " ", lib.Is(v))
	})
}

func u0002() string {
	return each(func(v any) string {
		switch x := v.(type) {
		case nil:
			return "nil"
		case lib.Sealed:
			return "S:" + x.Name()
		case lib.Open:
			return "O:" + x.Name()
		case fmt.Stringer:
			return "str"
		}
		return "-"
	})
}

func u0003() string { return each(lib.Kind) }

func u0004() string {
	d := doc("value")
	var byValue lib.Sealed = d
	var byPointer lib.Sealed = &d
	d.Sealed.Sealed = lib.Base{N: "changed"}
	var deep lib.Sealed = Deep{d}
	var p lib.Sealed = PDoc{&d.Sealed}
	d.Sealed.Sealed = lib.Base{N: "again"}
	conv := lib.Sealed(MethodName{d})
	return fmt.Sprint(byValue.Name(), " ", byPointer.Name(), " ", deep.Name(), " ", p.Name(), " ", conv.Name(), " ", lib.Describe(d), " ", lib.Describe(&d), " ", lib.Describe(Deeper{&Deep{d}, 0}), " ", lib.Describe(Gen[int]{Doc: d}))
}

func u0005() string {
	r := ""
	for _, v := range []any{Doc{}, &Doc{}, PDoc{}, Deep{}, Sealed{}} {
		_, ok := v.(lib.Sealed)
		r += fmt.Sprint(ok, " ")
		func() {
			defer func() { r += fmt.Sprint(recover(), "; ") }()
			r += v.(lib.Sealed).Name()
		}()
	}
	return r
}

func u0006() string {
	fn := FieldName{doc("fn"), "field"}
	mn := MethodName{doc("mn")}
	fs := FieldSealed{doc("fs"), 3}
	ms := MethodSealed{doc("ms")}
	_, a := any(fn).(lib.Sealed)
	_, b := any(fn).(lib.Open)
	_, c := any(&fn).(lib.Sealed)
	var s lib.Sealed = mn
	var t lib.Sealed = fs
	var u lib.Sealed = ms
	return fmt.Sprint(a, b, c, " ", fn.Name, " ", fn.Doc.Name(), " ", s.Name(), " ", mn.Doc.Name(), " ", t.Name(), fs.Sealed, " ", fs.Doc.Sealed.Name(), " ", u.Name(), " ", ms.Sealed(), " ", ms.Doc.Sealed.Name())
}

func u0007() string {
	sp := trace.Start("root")
	w := spanWrapper{sp, 2}
	pw := &spanWrapper{trace.Start("ptr"), 3}
	var asSpan trace.Span = w
	var asMarker embedded.Span = pw
	w.SetName("renamed")
	_, isSpan := asMarker.(trace.Span)
	m := markerOnly{}
	tm := twoMarkers{n: 1}
	_, tmSpan := any(tm).(embedded.Span)
	_, tmTracer := any(&tm).(embedded.Tracer)
	_, tmFull := any(tm).(trace.Span)
	return fmt.Sprint(asSpan.End(), "|", trace.Finish(w), "|", trace.Finish(pw), "|", trace.IsSpan(w), trace.IsSpan(pw), trace.IsMarker(w), trace.IsMarker(pw), isSpan, "|", trace.IsSpan(m), trace.IsMarker(m), trace.IsMarker(&m), trace.IsMarker(5), "|", tmSpan, tmTracer, tmFull, w.events+pw.events)
}

func u0008() string {
	g := Gen[int]{doc("g"), Box[int]{7}}
	g.Put(9)
	var s lib.Sealed = g
	var gt getter[int] = g
	pg := &Gen[string]{doc("pg"), Box[string]{"x"}}
	var ps getter[string] = pg
	pg.Put("y")
	gd := GenDirect[float64]{lib.Base{N: "gd"}, Box[float64]{1.5}}
	var gs getter[float64] = gd
	_, wrong := any(g).(getter[string])
	_, right := any(g).(getter[int])
	return fmt.Sprint(s.Name(), g.Get(), g.Kind(), " ", gt.Get(), gt.Name(), " ", ps.Get(), ps.Name(), pg.Kind(), " ", gs.Get(), gs.Name(), " ", wrong, right)
}

func u0009() string {
	d := doc("r")
	sealedType := reflect.TypeFor[lib.Sealed]()
	r := ""
	for _, v := range []any{d, &d, Sealed{}, PDoc{}, Deep{}, FieldName{}, MethodName{}, Direct{}, Gen[int]{}, lib.Base{}, lib.PBase{}, &lib.PBase{}} {
		t := reflect.TypeOf(v)
		names := ""
		for i := range t.NumMethod() {
			names += t.Method(i).Name + ","
		}
		r += fmt.Sprint(t, ":", t.NumMethod(), names, t.Implements(sealedType), " ")
	}
	return r + fmt.Sprint(sealedType.NumMethod(), sealedType.Method(0).Name, sealedType.Method(1).Name, sealedType.Method(1).PkgPath)
}

func u0010() string {
	a, b := doc("same"), doc("same")
	c := doc("other")
	var ia, ib, ic lib.Sealed = a, b, c
	m := map[lib.Sealed]int{a: 1, c: 2}
	m[b]++
	list := []lib.Sealed{a, &a, Sealed{lib.Base{N: "x"}}, lib.Base{N: "y"}, Deep{c}}
	names := ""
	for _, s := range list {
		names += s.Name() + ","
	}
	return fmt.Sprint(a == b, a == c, ia == ib, ia == ic, len(m), m[a], names, fmt.Sprintf(" %v %+v %T", a, a, ia))
}

func u0011() string {
	in := Sealed{lib.Base{N: "shared"}}
	p1, p2 := PDoc{&in}, PDoc{&in}
	var s1, s2 lib.Sealed = p1, &p2
	in.Sealed = &lib.PBase{N: "swapped"}
	d := Deeper{&Deep{doc("dd")}, 1}
	var s3 lib.Sealed = d
	d.Deep.Sealed.Sealed = lib.Base{N: "through the pointer"}
	return fmt.Sprint(s1.Name(), " ", s2.Name(), " ", s3.Name(), " ", p1 == p2)
}

func u0012() string {
	local := func(v any) string {
		type hasSealed interface{ lib.Sealed }
		type named interface{ Name() string }
		_, a := v.(hasSealed)
		_, b := v.(named)
		_, c := v.(interface {
			lib.Sealed
			fmt.Stringer
		})
		return fmt.Sprint(a, b, c)
	}
	return each(local)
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
	show(11, u0011)
	show(12, u0012)
}
