package main

import (
	"fmt"
	"iter"
)

// The variable of a range over a function is a copy of what the iterator yields, as an argument is. The loops here hold a defer or can
// block, so they keep the foreach form: the array inside the variable was the iterator's own, and each side saw the other's writes.
type grid struct {
	n int
	a [2]int
}

type pairs [2]int

type wrap[E any] struct{ v E }

var g grid
var arr [2]int
var ps pairs

func grids(yield func(grid) bool) {
	for i := 1; i < 3; i++ {
		g.n = i
		if !yield(g) {
			return
		}
		g.a[0]++
	}
}

func arrs(yield func([2]int, pairs) bool) {
	for range 2 {
		if !yield(arr, ps) {
			return
		}
		arr[1]++
	}
}

func twice[E any](p *E) iter.Seq2[int, E] {
	return func(yield func(int, E) bool) { _ = yield(0, *p) && yield(1, *p) }
}

func written() {
	for x := range grids {
		defer fmt.Println("deferred", x)
		x.a[1] += 10
		fmt.Println("written", x, g)
	}
}

func readLater() {
	for x := range grids {
		defer func() { fmt.Println("read later", x) }()
	}
	g.a[0] = 77
}

func blocks(ch chan grid) {
	var all []grid
	for x := range grids {
		x.a[1]++
		ch <- x
		all = append(all, x)
		x.a[1]++
	}
	g.a[1] = 5
	fmt.Println("blocks", all, <-ch, <-ch, g)
}

func addressed() {
	var kept []*grid
	for x := range grids {
		defer func() { fmt.Println("addressed", x, *kept[0]) }()
		kept = append(kept, &x)
		x.a[1]++
	}
	g.a[1] = 9
}

func both() {
	for x, y := range arrs {
		p := &x
		defer func() { fmt.Println("both later", *p, y) }()
		p[1] += 100
		y[0]++
		fmt.Println("both", x, y, arr, ps)
	}
}

func assignedValue() {
	var x [2]int
	var y pairs
	view := x[:]
	for x, y = range arrs {
		defer fmt.Print()
		x[0]--
		y[1]--
		fmt.Println("assigned", x, y, view, arr, ps)
	}
	var i, j any
	for i, j = range arrs {
		defer fmt.Print()
	}
	arr[0], ps[0] = 50, 60
	fmt.Println("any", i, j)
}

func genericCopy[E any](p *E, w func(*E)) {
	for i, x := range twice(p) {
		defer fmt.Print()
		w(&x)
		fmt.Println("generic", i, x, *p)
	}
	for _, x := range twice(&wrap[E]{*p}) {
		defer fmt.Print()
		w(&x.v)
		fmt.Println("generic field", x, *p)
	}
}

// An interface variable that a range assigns holds a copy of the element, whatever the clause ranges over.
func intoAny() {
	var v any
	s := []grid{g}
	for _, v = range s {
	}
	s[0].a[0] = -1
	fmt.Println("slice", v)

	rows := [][2]int{arr}
	for _, v = range rows {
	}
	rows[0][0] = -1
	fmt.Println("slice of arrays", v)

	table := [1]grid{g}
	for _, v = range &table {
	}
	table[0].a[0] = -1
	fmt.Println("array", v)

	m := map[int]grid{1: g}
	kept := m[1].a
	for _, v = range m {
	}
	fmt.Println("map", v, kept)

	var k any
	for k = range map[pairs]bool{ps: true} {
	}
	fmt.Println("key", k)
}

func valueCopies() {
	written()
	readLater()
	blocks(make(chan grid, 2))
	addressed()
	both()
	assignedValue()
	genericCopy(&g, func(p *grid) { p.a[1] = -5 })
	genericCopy(&arr, func(p *[2]int) { p[1] = -6 })
	genericCopy(&ps, func(p *pairs) { p[1] = -7 })
	intoAny()
	fmt.Println(g, arr, ps)
}
