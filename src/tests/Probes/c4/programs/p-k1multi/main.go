package main

import (
	"fmt"
	"k1multi/lib"
)

type E struct{ lib.Mid }
type EP struct{ *lib.Mid }
type EG struct{ lib.Gen[int] }
type EA struct{ E; M map[string]lib.Mid }
type Df E

func ret(e E) E { e.A[0]++; return e }
func gen[T any](v T) (T, T) { w := v; return v, w }

func main() {
	e := E{lib.Mid{In: lib.In{A: [2]int{1, 2}}, N: 3}}
	f := e
	f.A[0] = 9
	fmt.Println(e, f)
	fmt.Println(ret(e), e)
	g := EG{lib.Gen[int]{V: [2]int{1, 2}}}
	h := g
	h.V[1] = 7
	fmt.Println(g, h)
	ea := EA{E: e, M: map[string]lib.Mid{"a": e.Mid}}
	eb := ea
	eb.A[1] = 6
	x := ea.M["a"]
	x.A[0] = 77
	fmt.Println(ea, eb, x)
	d := Df(e)
	d.A[0] = 21
	fmt.Println(e, d)
	m := e.Mid
	n := lib.Str(&m)
	fmt.Println(m, *n, lib.B(*n) == "z", lib.B(m) == "")
	p := EP{&m}
	q := *p.Mid
	q.A[1] = 31
	fmt.Println(m, q)
	a, b := gen(e)
	b.A[0] = 12
	fmt.Println(a, b)
	arr := [2]E{e, e}
	ar2 := arr
	ar2[1].A[1] = 13
	fmt.Println(arr, ar2)
	func() { e2 := e; func() { e2.A[0] = 14 }(); fmt.Println(e, e2) }()
	ps := &e
	*ps = f
	f.A[0] = 15
	fmt.Println(e, f)
	st := []E{e}
	st = append(st, st[0])
	st[1].A[0] = 16
	fmt.Println(st)
	for i, v := range st { v.A[0] = i; _ = v }
	fmt.Println(st)
	fmt.Println(e == f, e == E{lib.Mid{In: lib.In{A: [2]int{9, 2}}, N: 3}})

	s := []int{1, 2, 3}
	lib.Write(s...)
	fmt.Println(s)
	k := lib.Keep(s...)
	k[1] = 98
	fmt.Println(s, lib.App(s...), s)
	w := &lib.W{}
	w.Add(s...)
	fmt.Println(s)
	var i lib.I = w
	i.Do(s...)
	fmt.Println(s)
	fv := lib.Write
	s[0] = 0
	fv(s...)
	fmt.Println(s)
	lit := func(xs ...int) { xs[2] = 5 }
	lit(s[0:3]...)
	fmt.Println(s)
	defer func() { fmt.Println("def", s) }()
	defer lib.Write(s...)
	s[0] = 0
	fmt.Println(cap(lib.Keep(make([]int, 1, 9)...)), lib.Keep([]int(nil)...) == nil, lib.Keep() == nil)

	func() {
		defer func() { fmt.Println("outer", recover()) }()
		func() { defer func() { fmt.Println("viaExp", lib.ExpRec()) }(); panic("p1") }()
	}()
	func() {
		defer func() { fmt.Println("outer", recover()) }()
		func() { defer lib.ExpRec(); panic("p2") }()
	}()
	func() {
		defer func() { fmt.Println("outer", recover()) }()
		func() { defer lib.FV(); panic("p3") }()
	}()
	func() {
		defer func() { fmt.Println("outer", recover()) }()
		lib.Defers()
	}()
}
