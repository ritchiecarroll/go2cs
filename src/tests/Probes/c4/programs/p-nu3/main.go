package main

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
)

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "panic", r)
		}
	}()
	fmt.Println(n, f())
}

type R struct{ n int }

func (r *R) Rec() { recover() }

func set[T any](p *T, v T)         { *p = v }
func setA[T ~[2]int](p *T, v T)    { *p = v }

type Box[T any] struct{ V T }

func setV[T any](b *Box[T], v T) { b.V = v }
func swap[T any](a, b *T)        { *a, *b = *b, *a }

func lit(n int) (out string) {
	defer func() { if r := recover(); r != nil { out = "goes on" } }()
	func() {
		f := func() { recover() }
		defer func(g func()) { g() }(f)
		panic("x")
	}()
	return "stopped"
}
func lit2(n int) (out string) {
	defer func() { if r := recover(); r != nil { out = "goes on" } }()
	func() {
		f := func() { recover() }
		g := func(n int) { f() }
		defer g(1)
		panic("x")
	}()
	return "stopped"
}

type I interface{ Rec() }

func main() {
	x := &R{}
	try("reflect type", func() any {
		func() { defer reflect.TypeOf(x).Method(0).Func.Interface().(func(*R))(x); panic("p") }()
		return "recovered"
	})
	try("expr var", func() any { func() { me := (*R).Rec; defer me(x); panic("p") }(); return "recovered" })
	try("expr", func() any { func() { defer (*R).Rec(x); panic("p") }(); return "recovered" })
	try("iface expr", func() any { func() { defer I.Rec(x); panic("p") }(); return "recovered" })
	try("makefunc", func() any {
		func() {
			f := reflect.MakeFunc(reflect.TypeOf(func() {}), func([]reflect.Value) []reflect.Value { recover(); return nil })
			defer f.Interface().(func())()
			panic("p")
		}()
		return "recovered"
	})
	try("value method", func() any { func() { f := x.Rec; defer f(); panic("p") }(); return "recovered" })
	c := map[string]int{}
	for i := range 3000 { c["a "+lit(i)]++; c["b "+lit2(i)]++ }
	fmt.Println(c)

	a := [2]int{1, 2}
	s := a[:]
	e := &a[0]
	w := &a
	set(&a, [2]int{8, 9})
	fmt.Println(a, s, *e, *w)
	a = [2]int{1, 2}
	s = a[:]
	setA(&a, [2]int{8, 9})
	fmt.Println(a, s)
	b := Box[[2]int]{[2]int{1, 2}}
	s = b.V[:]
	setV(&b, [2]int{8, 9})
	fmt.Println(b, s)
	p, q := [2]int{1, 2}, [2]int{3, 4}
	s = p[:]
	swap(&p, &q)
	fmt.Println(p, q, s)
	rows := [][2]int{{3, 3}, {2, 2}, {1, 1}}
	s = rows[0][:]
	slices.Reverse(rows)
	fmt.Println(rows, s)
	s = rows[0][:]
	slices.SortFunc(rows, func(a, b [2]int) int { return b[0] - a[0] })
	fmt.Println(rows, s)
	fmt.Println(errors.New("done"))
}
