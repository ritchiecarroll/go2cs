// UnnamedStructTargets writes fields of a pointer to an unnamed struct from a range clause and from a select receive.
package main

import "fmt"

type pair struct{ k, v int }

func make1() *struct{ k, v int } { return &struct{ k, v int }{} }

func main() {
	xs := []int{4, 5, 6}
	h := &struct{ k, v int }{}
	for h.k, h.v = range xs {
	}
	fmt.Println(h.k, h.v)
	for h.k = range xs {
	}
	for _, h.v = range xs {
		fmt.Println(*h)
	}
	n := &pair{}
	for n.k, n.v = range xs {
	}
	fmt.Println(*n)
	g := make1()
	for g.k, g.v = range map[int]int{7: 8} {
	}
	fmt.Println(*g)
	h.k, h.v = 1, 2
	h.k = 5
	h.k++
	h.v += 3
	fmt.Println(*h)
	ch := make(chan int, 2)
	ch <- 3
	ch <- 4
	close(ch)
	var ok bool
	for h.k = range ch {
		fmt.Println(h.k)
	}
	h.v, ok = <-ch
	fmt.Println(*h, ok)
	for h.k = range 4 {
	}
	fmt.Println(h.k)
	select {
	case h.k = <-ch:
	default:
	}
	fmt.Println(h.k)
	var w struct{ in *struct{ a, b int } }
	w.in = &struct{ a, b int }{}
	for w.in.a, w.in.b = range xs {
	}
	fmt.Println(*w.in)
	arr := [2]*struct{ a, b int }{{}, {}}
	for arr[1].a, arr[1].b = range xs {
	}
	fmt.Println(*arr[1])
	h.k, h.v = two()
	fmt.Println(*h)

	nested()
	untouchedIndex()
}

func two() (int, int) { return 11, 12 }

type outer struct {
	in  *struct{ a, b int }
	arr [3]int
	m   map[string]int
	err error
}

func nested() {
	xs := []int{4, 5, 6}
	o := &struct {
		in   *struct{ a, b int }
		arr  [3]int
		s    []int
		m    map[string]int
		e    any
		pair struct{ x, y [2]int }
	}{in: &struct{ a, b int }{}, s: make([]int, 3), m: map[string]int{}}
	for o.in.a, o.in.b = range xs {
	}
	for o.arr[1], o.arr[2] = range xs {
	}
	for (o.s[0]), (o.s[1]) = range xs {
	}
	for (o.in.a) = range 9 {
	}
	for o.m["a"], o.m["b"] = range xs {
	}
	for _, o.e = range xs {
	}
	fmt.Println(*o.in, o.arr, o.s, o.m, o.e)
	for _, o.pair.y = range [][2]int{{1, 2}, {3, 4}} {
	}
	for o.pair.x[0], o.pair.x[1] = range func(y func(int, int) bool) { _ = y(1, 2) && y(3, 4) } {
	}
	fmt.Println(o.pair)
	ch := make(chan int, 8)
	for i := range 8 {
		ch <- i
	}
	var ok struct{ v bool }
	q := &ok
	r := &struct{ ok bool }{}
	select {
	case o.in.a, q.v = <-ch:
	}
	select {
	case o.arr[0], r.ok = <-ch:
	}
	select {
	case o.s[2], r.ok = <-ch:
	}
	select {
	case o.m["z"], r.ok = <-ch:
	}
	select {
	case o.e = <-ch:
	}
	select {
	case o.pair.x[1] = <-ch:
	}
	fmt.Println(*o.in, o.arr, o.s, o.m, o.e, o.pair, ok, *r)
	arrs := make(chan [2]int, 1)
	arrs <- [2]int{8, 9}
	select {
	case o.pair.y = <-arrs:
	}
	n := &outer{in: o.in}
	for n.in.a, n.arr[2] = range xs {
	}
	select {
	case n.in.b = <-ch:
	}
	fmt.Println(o.pair, *n.in, n.arr)
}

// untouchedIndex stores at an index that `new` gives: it runs nothing, so nothing moves ahead of the call.
func untouchedIndex() {
	s := make([]int, 2)
	n := 0
	s[*new(int)], n = two()
	fmt.Println(s, n)
}
