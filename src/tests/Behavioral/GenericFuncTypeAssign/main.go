package main

import "fmt"

type gf[T any] func() T

type pair[K comparable, V any] func(K) V

func plain[T any](h func() T) T {
	var f gf[T] = h
	return f()
}

func assign[T any](h func() T) T {
	var f gf[T]
	f = h
	return f()
}

func back[T any](g gf[T]) T {
	var h func() T = g
	return h()
}

func ret[T any](h func() T) gf[T] {
	return h
}

func callee[T any](g gf[T]) T { return g() }

func arg[T any](h func() T) T {
	return callee[T](h)
}

func nilFunc[T any]() bool {
	var h func() T
	var f gf[T] = h
	return f == nil
}

func inLiteral[T any](h func() T) T {
	run := func() T {
		var f gf[T] = h
		return f()
	}
	return run()
}

type box[T any] struct{ v T }

func (b box[T]) getter() gf[T] {
	h := func() T { return b.v }
	var f gf[T]
	f = h
	return f
}

func twoParams[K comparable, V any](m map[K]V) pair[K, V] {
	var p pair[K, V] = func(k K) V { return m[k] }
	var plainP func(K) V = p
	return plainP
}

func sliceElems[T any](h func() T) T {
	fs := []gf[T]{h, h}
	return fs[1]()
}

func arrayElems[T any](h func() T) T {
	as := [2]gf[T]{h, h}
	return as[0]()
}

func keyedElems[T any](h func() T) T {
	ks := []gf[T]{1: h}
	return ks[1]()
}

type sbox[T any] struct{ f func() T }

type gbox[T any] struct{ g gf[T] }

func plainField[T any](x gf[T]) T {
	b := sbox[T]{f: x}
	return b.f()
}

func namedField[T any](h func() T) T {
	b := gbox[T]{g: h}
	return b.g()
}

type nf func() int

func nested(h func() int) int {
	fs := [][]nf{{h}, {h, h}}
	return fs[1][1]()
}

func nestedGeneric[T any](h func() T) T {
	fs := [][]gf[T]{{h}, {h, h}}
	return fs[1][0]()
}

type pbox struct{ f nf }

func elidedPlain(h func() int) int {
	e := []pbox{{f: h}, {h}}
	p := []*pbox{{f: h}, {h}}
	return e[0].f() + e[1].f() + p[0].f() + p[1].f()
}

type tbox[T any] struct {
	f gf[T]
	n int
}

func elidedGeneric[T any](h func() T) T {
	e := []tbox[T]{{f: h}, {h, 2}}
	p := []*tbox[T]{{f: h}}
	g := gf[T](h)
	s := []sbox[T]{{f: g}, {g}}
	_ = s[1].f()
	_ = e[1].n
	_ = e[1].f()
	_ = p[0].f()
	return e[0].f()
}

func main() {
	fmt.Println(plain(func() int { return 7 }))
	fmt.Println(assign(func() string { return "s" }))
	fmt.Println(back(gf[int](func() int { return 3 })))
	fmt.Println(ret(func() float64 { return 2.5 })())
	fmt.Println(arg(func() int { return 11 }))
	fmt.Println(nilFunc[int]())
	fmt.Println(inLiteral(func() string { return "lit" }))
	fmt.Println(box[int]{v: 42}.getter()())
	fmt.Println(twoParams(map[string]int{"a": 1})("a"))
	fmt.Println(sliceElems(func() int { return 5 }))
	fmt.Println(arrayElems(func() string { return "arr" }))
	fmt.Println(keyedElems(func() int { return 9 }))
	fmt.Println(plainField(gf[string](func() string { return "fld" })))
	fmt.Println(namedField(func() int { return 13 }))
	fmt.Println(nested(func() int { return 17 }))
	fmt.Println(nestedGeneric(func() string { return "nest" }))
	fmt.Println(elidedPlain(func() int { return 1 }))
	fmt.Println(elidedGeneric(func() string { return "elided" }))
}
