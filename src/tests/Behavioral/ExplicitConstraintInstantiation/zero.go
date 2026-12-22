package main

import (
	"fmt"

	"ExplicitConstraintInstantiation/lib"
)

type namer interface{ Name() string }

type both interface {
	Name() string
	Extra() int
}

type embeds interface {
	namer
	Extra() int
}

type pod struct{ n string }

func (p *pod) Name() string {
	if p == nil {
		return "<nil>"
	}
	return p.n
}
func (p *pod) Extra() int      { return 9 }
func (p *pod) Take(i int) bool { return p == nil }

type val string

func (v val) Name() string { return "v" + string(v) }
func (v val) Extra() int   { return len(v) }

func zeroSlice[T namer](xs []T) any { var z T; return z }

func slot[T namer](xs []T) []any { var z T; return []any{z, len(xs)} }

func send[T namer](xs []T) namer {
	c := make(chan namer, 1)
	var z T
	c <- z
	return <-c
}

func missing[T namer](xs []T) string {
	m := map[string]T{}
	for _, x := range xs {
		m[x.Name()] = x
	}
	return m["none"].Name() + m["a"].Name()
}

func made[T namer](xs []T) (s string) {
	for _, p := range make([]T, 2) {
		s += p.Name()
	}
	return s + (*new(T)).Name()
}

func zero[T both]() namer       { var z T; return z }
func zeroE[T embeds](_ T) namer { var z T; return z }
func orElse[T both](v T, ok bool) (r namer) {
	var z T
	if ok {
		z = v
	}
	return z
}

// pick only makes the zero value, which comes back as a nil *pod.
func pick[T namer](_ T) T { var z T; return z }

func names[T namer](xs []T) (out []string) {
	ys := make([]T, 0, len(xs))
	ys = append(ys, xs...)
	for _, y := range ys {
		out = append(out, y.Name())
	}
	return
}

type named[E any] interface{ Take(E) bool }

func inline[E any, T interface{ Take(E) bool }](v T, e E) any {
	var z T
	fmt.Println(z.Take(e), v.Take(e))
	return z
}

func byName[E any, T named[E]](v T, e E) any {
	var z T
	fmt.Println(z.Take(e), v.Take(e))
	return z
}

func inlineS[E any, T interface{ Take(E) bool }](v []T, e E) any {
	var z T
	fmt.Println(z.Take(e), v[0].Take(e))
	return z
}

type cmp interface {
	comparable
	Take(int) bool
}

func compared[T cmp](v T) any {
	var z T
	fmt.Println(z.Take(1), v == z)
	return z
}

// spare shows a zero value past the length of a slice made with capacity.
func spare[T namer]() string { s := make([]T, 0, 2); s = s[:1]; return s[0].Name() }

// The same zero values under a constraint closed over T itself.
type lesser[T any] interface {
	Less(T) bool
	Name() string
}

func (p *pod) Less(o *pod) bool { return p == nil && o != nil }
func (v val) Less(o val) bool   { return v < o }

func selfZero[T lesser[T]]() string           { var z T; return z.Name() }
func selfLess[T lesser[T]](x T) (bool, bool)  { var z T; return z.Less(x), x.Less(z) }
func selfSpare[T lesser[T]]() string          { s := make([]T, 0, 2); s = s[:1]; return s[0].Name() }
func selfAny[T lesser[T]]() any               { var z T; return z }
func selfBoth[T lesser[T]](x T) (string, any) { ok, _ := selfLess(x); return selfZero[T](), ok }

func show(vs ...any) {
	for _, v := range vs {
		if n, ok := v.(namer); ok {
			fmt.Printf("%T %v %q; ", v, v != nil, n.Name())
		} else {
			fmt.Printf("%T %v; ", v, v)
		}
	}
	fmt.Println()
}

// zeroValues makes the zero value of a constrained type parameter instantiated with a pointer: Go's is a nil *pod, whose
// methods run, and which an interface holds as a typed nil.
func zeroValues() {
	ps := []*pod{{"a"}, {"b"}}
	vs := []val{"x"}
	show(zeroSlice(ps), zeroSlice(vs), zeroSlice[*pod](nil))
	show(slot(ps)...)
	show(slot(vs)...)
	show(send(ps), send(vs))
	fmt.Println(missing(ps), missing(vs), made(ps), made(vs), names(ps), names(vs))
	show(zero[*pod](), zero[val](), zeroE(ps[0]), zeroE(vs[0]))
	show(orElse(ps[0], true), orElse(ps[0], false), orElse(val("q"), false))
	fmt.Println(zero[*pod]() == nil, zeroE(ps[1]) == nil, send(ps) != nil)
	f := zero[*pod]
	show(f())
	show(lib.Zero(ps), lib.Zero(vs), lib.Last(ps[:0]), lib.Last(ps))
	show(lib.Boxed(ps)...)
	show(lib.Boxed(vs)...)
	p := ps[0]
	fmt.Println(inline(p, 1) != nil, byName(p, 1) != nil, inlineS([]*pod{p}, 1) != nil, compared(p) != nil)
	fmt.Println(pick(p) == nil, pick(p).Name(), pick(vs[0]).Name())
	fmt.Println(spare[*pod](), spare[val](), selfSpare[*pod](), selfSpare[val]())
	fmt.Println(selfZero[*pod](), selfZero[val]())
	fmt.Println(selfLess(p))
	fmt.Println(selfLess(vs[0]))
	fmt.Println(selfBoth(p))
	show(selfAny[*pod](), selfAny[val]())
}
