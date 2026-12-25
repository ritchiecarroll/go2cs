package main

import (
	"fmt"
	"sync"
)

var log []string

func put(vs ...any) { log = append(log, fmt.Sprint(vs...)) }

type T struct {
	name string
	arr  [2]int
}

func (t T) V15(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 int) {
	put("V15 ", t.name, t.arr, " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15)
}
func (t T) V16(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	put("V16 ", t.name, t.arr, " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16)
}
func (t T) V17(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
	put("V17 ", t.name, t.arr, " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17)
}
func (t *T) P16(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	put("P16 ", t.name, t.arr, " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16)
}
func (t *T) P18(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17, a18 int) {
	put("P18 ", t.name, t.arr, " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17+a18)
}
func (t T) Var(vs ...int) { put("Var ", t.name, " ", len(vs), vs) }

type I interface {
	V16(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int)
	V17(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int)
}

type G[E any] struct{ e E }

func (g G[E]) W17(e E, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	put("W17 ", g.e, e, " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16)
}

func f16(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16 int) {
	put("f16 ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16)
}
func f17(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
	put("f17 ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17)
}
func f20(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17, a18, a19, a20 int) {
	put("f20 ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17+a18+a19+a20)
}
func g17(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
	put("g17 ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17)
}
func mixed(s string, arr [2]int, t T, p *T, f func() int, a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13 int) {
	put("mixed ", s, arr, t.name, t.arr, p.name, f(), " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13)
}
func sumOf(vs ...int) (s int) {
	for _, v := range vs {
		s += v
	}
	return
}
func vr(vs ...int) { put("vr ", len(vs), " ", sumOf(vs...)) }
func res17(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) int {
	put("res17 ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17)
	return a1
}

var n int

func next() int { n++; return n }

func order(tag string) T { put("order ", tag, " ", n); return T{name: tag} }

// d1: a receiver that changes after the statement, at 15, 16 and 17 arguments
func d1() {
	t := T{"first", [2]int{1, 2}}
	defer t.V15(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)
	defer t.V16(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	defer t.V17(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
	t.name, t.arr[0] = "changed", 9
}

// d2: a pointer receiver read at the statement, the pointee changes, the variable is assigned
func d2() {
	a, b := &T{name: "a"}, &T{name: "b"}
	p := a
	defer p.P16(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	defer p.P18(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18)
	p = b
	a.name = "a2"
}

// d3: a function value assigned after the statement
func d3() {
	fn := f17
	defer fn(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
	fn = g17
	var lit = func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
		put("lit ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17)
	}
	defer lit(2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18)
	lit = nil
}

// d4: arguments evaluated in order at the statement, the receiver first
func d4() {
	n = 0
	defer order("recv").V17(next(), next(), next(), next(), next(), next(), next(), next(), next(), next(), next(), next(), next(), next(), next(), next(), next())
	put("after ", n)
	n = 100
}

// d5: values of several kinds copied at the statement
func d5() {
	s, arr, t := "s", [2]int{1, 2}, T{"t", [2]int{3, 4}}
	p := &T{name: "p"}
	c := 5
	f := func() int { return c }
	defer mixed(s, arr, t, p, f, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13)
	s, arr[0], t.name, t.arr[1], p.name, c = "s2", 9, "t2", 9, "p2", 6
	f = nil
}

// d6: an interface receiver, a generic receiver, a variadic callee, a spread, a result that is dropped
func d6() {
	var i I = T{name: "iface"}
	defer i.V16(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	defer i.V17(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
	i = T{name: "other"}
	g := G[string]{"g"}
	defer g.W17("e", 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16)
	g.e = "g2"
	xs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18}
	defer vr(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18)
	defer vr(xs...)
	defer T{name: "lit"}.Var(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19)
	defer res17(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
	xs[0] = 100
}

// d7: a func literal with 17 parameters, a closure over a variable, and a named result
func d7() (r int) {
	x := 1
	defer func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
		r = a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13 + a14 + a15 + a16 + a17 + x
	}(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
	x = 1000
	return 0
}

// d8: variables as the 17 arguments, changed after
func d8() {
	a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 := 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17
	defer f17(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17)
	defer fmt.Println(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17)
	defer f20(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17, a1, a2, a3)
	a1, a17 = 100, 1700
	_, _ = a1, a17
}

// d9: a panic and recover through a wide deferred call
func d9() (out string) {
	defer func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int, tag string) {
		out = fmt.Sprint(tag, " ", recover(), " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17)
	}(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, "rec")
	panic("boom")
}

// g1: go with a receiver and a function value that change after
func g1() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	got := map[string]int{}
	rec := func(tag string) func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
		return func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17 int) {
			mu.Lock()
			got[tag] = a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13 + a14 + a15 + a16 + a17
			mu.Unlock()
			wg.Done()
		}
	}
	fn := rec("one")
	wg.Add(2)
	go fn(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17)
	fn = rec("two")
	go fn(2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18)
	wg.Wait()
	put("g1 ", got["one"], " ", got["two"])
	t := T{name: "go"}
	done := make(chan bool)
	go func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15, a16, a17, a18 int, t T) {
		put("g1 lit ", t.name, " ", a1+a2+a3+a4+a5+a6+a7+a8+a9+a10+a11+a12+a13+a14+a15+a16+a17+a18)
		done <- true
	}(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, t)
	t.name = "late"
	<-done
}

func main() {
	for i, f := range []func(){d1, d2, d3, d4, d5, d6, d8, g1} {
		log = nil
		f()
		for _, l := range log {
			fmt.Println(i+1, l)
		}
	}
	fmt.Println("d7", d7())
	fmt.Println("d9", d9())
}
