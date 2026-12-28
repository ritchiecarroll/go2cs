package main

import (
	"fmt"
	"reflect"
	"runtime"

	"go2cs/PromotedNilEmbedded/lib"
)

// The value of a promoted pointer method, o.m, is the value of (&o.part).m: Go finds the embedded field where the func value is
// made, so a nil o panics there and not at the call.

type part struct{ n int }

func (p *part) m(int)         { fmt.Print("ran ") }
func (p *part) q()            { fmt.Print("quiet ") }
func (p *part) add(k int) int { p.n += k; return p.n }
func (p *part) isNil() bool   { return p == nil }
func (p part) v(int)          { fmt.Print("ran ") }

type outer struct{ part }

type below struct {
	k int
	outer
}

type gen[T any] struct {
	t T
	part
}

type viaPtr struct{ *outer }

type viaTwo struct{ *viaPtr }

func mkVia() viaPtr { say("mk"); return viaPtr{} }

func deref(o *outer) {
	f := o.m
	o = &outer{}
	say("bound")
	f(o.n)
}

type hold struct{ f func(int) }

type wraps struct{ lib.Outer }

func (o *outer) own() func(int) { return o.m }

func (o *outer) ownAfterUse() func(int) {
	o.n++
	return o.m
}

func bind(name string, f func()) {
	defer func() { fmt.Println(name, recover()) }()
	f()
}

func use(func(int))          { fmt.Print("used ") }
func use2(func(int), int)    { fmt.Print("used ") }
func say(s string) int       { fmt.Print(s, " "); return 1 }
func get(o *outer) func(int) { return o.m }
func set(o *outer) (f func(int)) {
	f = o.m
	return
}
func getGen[T any](g *gen[T]) func(int) { return g.m }
func mk() *outer                        { say("mk"); return nil }

var pkgOuter *outer
var pkgFine = &outer{part{40}}
var pkgAdd = pkgFine.add

func promotedMethodValues() {
	var o *outer
	var d *below
	var g *gen[string]
	var pp **outer
	var p *part
	os := []*outer{nil}
	m := map[string]*outer{}

	bind("define", func() { f := o.m; say("bound"); f(1) })
	bind("var", func() { var f = o.m; say("bound"); _ = f })
	bind("assign", func() { var f func(int); f = o.m; say("bound"); _ = f })
	bind("blank", func() { _ = o.m; say("bound") })
	bind("two", func() { f, h := o.m, o.q; say("bound"); _, _ = f, h })
	bind("argument", func() { use(o.m) })
	bind("argument and call", func() { use2(o.m, say("f")) })
	bind("call and define", func() { x, f := say("f"), o.m; say("bound"); _, _ = x, f })
	bind("result", func() { f := get(o); say("bound"); _ = f })
	bind("named result", func() { f := set(o); say("bound"); _ = f })
	bind("own method", func() { f := o.own(); say("bound"); _ = f })
	bind("field", func() { h := hold{o.m}; say("bound"); _ = h })
	bind("element", func() { h := []func(int){o.m}; say("bound"); _ = h })
	bind("map value", func() { h := map[int]func(int){1: o.m}; say("bound"); _ = h })
	bind("interface", func() { var h any = o.m; say("bound"); _ = h })
	bind("send", func() { c := make(chan func(int), 1); c <- o.m; say("bound") })
	bind("if", func() {
		if f := o.m; f != nil {
			say("bound")
		}
	})
	bind("compare", func() { fmt.Print(o.m == nil, " ") })
	bind("and", func() {
		if say("x") == 1 && o.m != nil {
			say("bound")
		}
	})
	bind("deep", func() { use(d.m) })
	bind("deep field", func() { use(d.outer.m) })
	bind("deep define", func() { f := d.m; say("bound"); _ = f })
	bind("generic", func() { use(g.m) })
	bind("generic func", func() { f := getGen(g); say("bound"); _ = f })
	bind("value method", func() { use(o.v) })
	bind("slice element", func() { use(os[0].m) })
	bind("map element", func() { use(m["x"].m) })
	bind("map element define", func() { f := m["x"].m; say("bound"); _ = f })
	bind("double pointer", func() { use((*pp).m) })
	bind("call", func() { use(mk().m) })
	bind("call define", func() { f := mk().m; say("bound"); _ = f })
	bind("package variable", func() { use(pkgOuter.m) })
	bind("defer argument", func() { defer use(o.m); say("after") })
	bind("go argument", func() { go use(o.m); say("after") })
	bind("defer", func() { defer o.m(1); say("after") })
	bind("through a pointer", func() { v := viaPtr{}; use(v.m) })
	bind("define through a pointer", func() { v := viaPtr{}; f := v.m; say("bound"); _ = f })
	bind("pointer to a pointer", func() { var v *viaPtr; use(v.m) })
	bind("two pointers", func() { v := &viaTwo{&viaPtr{}}; f := v.m; say("bound"); _ = f })
	bind("defer through a pointer", func() { v := viaPtr{}; defer v.m(say("f")); say("after") })
	bind("go through a pointer", func() { v := viaPtr{}; go v.m(say("f")); say("after") })
	bind("defer a call", func() { defer mk().m(say("f")); say("after") })
	bind("call of a call", func() { mkVia().m(say("f")) })
	bind("value of a call", func() { use2(mkVia().m, say("f")) })
	bind("defer on a variable that changes", func() { v := o; defer v.m(say("f")); v = &outer{}; say("after") })
	bind("deref parameter", func() { deref(nil) })
	bind("library", func() { var l *lib.Outer; f := l.M; say("bound"); _ = f })
	bind("library embed", func() { var l *wraps; f := l.M; say("bound"); _ = f })
	bind("method expression", func() { f := (*outer).m; say("bound"); f(o, 1) })

	// no panic: the pointer itself is the receiver
	bind("own pointer", func() { f := p.isNil; fmt.Print(f(), " ") })
	bind("quiet", func() { f := p.q; f() })

	// not nil: the func value keeps the place it was made from
	fine := &outer{part{1}}
	add := fine.add
	keep := fine
	fine = &outer{part{100}}
	fmt.Println(add(2), keep.n, fine.n)
	add2 := fine.add
	fine.part = part{7}
	fmt.Println(add2(1), fine.n)
	dd := &below{outer: outer{part{3}}}
	fs := []func(int) int{dd.add, dd.outer.add, dd.outer.part.add}
	for _, f := range fs {
		f(1)
	}
	fmt.Println(dd.n)
	gg := &gen[int]{}
	gadd := gg.add
	gadd(4)
	fmt.Println(gg.n)
	fmt.Println(pkgAdd(2), pkgFine.n)
	o2 := &outer{}
	o2.ownAfterUse()(1)
	fmt.Println(o2.n)
	var lo lib.Outer
	inc := (&lo).Add
	inc()
	inc()
	fmt.Println(lo.N)
	var lc lib.Closed
	inc = (&lc).Add
	inc()
	fmt.Println(lc.N)
	name := runtime.FuncForPC(reflect.ValueOf(fine.m).Pointer()).Name()
	fmt.Println(name, fmt.Sprintf("%T", fine.add))
}
