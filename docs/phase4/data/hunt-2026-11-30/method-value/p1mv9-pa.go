package main

import "fmt"

type AC struct{ arr [2]int }

func (c AC) First() int { return c.arr[0] }

type A [2]int

func (a A) First() int { return a[0] }

type AV struct{ AC }

type Deep struct{ in struct{ ac AC } }

func (d Deep) First() int { return d.in.ac.arr[0] }

type G[T any] struct{ arr [2]T }

func (g G[T]) First() T { return g.arr[0] }

type Firster interface{ First() int }

func apply(f func() int, mut func()) int { mut(); return f() }

func mk() AC { return AC{[2]int{7, 0}} }

var pkgA = A{1, 0}
var pkgAFirst = pkgA.First

func main() {
	// 1: a local struct holding an array, a named array, a value embed, a deep field, a generic struct
	s := AC{[2]int{1, 0}}
	f1 := s.First
	s.arr[0] = 9
	a := A{2, 0}
	f2 := a.First
	a[0] = 9
	v := AV{AC{[2]int{3, 0}}}
	f3 := v.First
	v.arr[0] = 9
	d := Deep{}
	d.in.ac.arr[0] = 4
	f4 := d.First
	d.in.ac.arr[0] = 9
	g := G[int]{[2]int{5, 0}}
	f5 := g.First
	g.arr[0] = 9
	fmt.Println("locals:", f1(), f2(), f3(), f4(), f5())

	// 2: through a pointer, a slice element, an array element, a map element, a field
	p := &AC{[2]int{1, 0}}
	g1 := p.First
	p.arr[0] = 9
	sl := []AC{{[2]int{2, 0}}}
	g2 := sl[0].First
	sl[0].arr[0] = 9
	ar := [1]AC{{[2]int{3, 0}}}
	g3 := ar[0].First
	ar[0].arr[0] = 9
	m := map[string]AC{"k": {[2]int{4, 0}}}
	g4 := m["k"].First
	m["k"] = AC{[2]int{9, 0}}
	h := struct{ ac AC }{AC{[2]int{5, 0}}}
	g5 := h.ac.First
	h.ac.arr[0] = 9
	fmt.Println("paths:", g1(), g2(), g3(), g4(), g5())

	// 3: as an argument, in a closure, in go, as an interface method value, a call result
	t := AC{[2]int{1, 0}}
	r1 := apply(t.First, func() { t.arr[0] = 9 })
	u := AC{[2]int{2, 0}}
	c := func() func() int { return u.First }()
	u.arr[0] = 9
	w := AC{[2]int{3, 0}}
	ch := make(chan int)
	wf := w.First
	go func() { ch <- wf() }()
	w.arr[0] = 9
	var i Firster = AC{[2]int{4, 0}}
	h1 := i.First
	i = AC{[2]int{9, 0}}
	k := mk().First
	fmt.Println("uses:", r1, c(), <-ch, h1(), k())

	// 4: a loop variable, a range value, a package variable, a method expression
	var fs []func() int
	for _, e := range []AC{{[2]int{1, 0}}, {[2]int{2, 0}}} {
		fs = append(fs, e.First)
		e.arr[0] = 9
	}
	pkgA[0] = 9
	me := AC.First
	x := AC{[2]int{6, 0}}
	fmt.Println("loops:", fs[0](), fs[1](), pkgAFirst(), me(x))
}
