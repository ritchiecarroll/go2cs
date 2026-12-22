package main

import (
	"errors"
	"fmt"
	"strconv"
)

// The arguments of a call that returns several values, and the operands of a comma-ok form, are read after the calls in
// them, as in any other statement: `v, w := two(x, b())` passes the x that b left. In an if, for or switch header, too.

type node struct {
	n    int
	next *node
	err  error
}

var (
	x  = 1
	p  = &node{n: 1}
	m  = map[int]int{1: 10, 2: 20, 12: 120, 111: 5}
	ch = make(chan int, 10)
	i  any
	s  = []int{0, 1, 2, 3}
)

//go:noinline
func b() int {
	x += 10
	p.n += 10
	i = "changed"
	return 100
}

func reset() {
	x, i = 1, 7
	p = &node{n: 1}
	s = []int{0, 1, 2, 3}
}

func say(t string) int { fmt.Print(t, " "); return len(t) }

func two(a, b int) (int, int)                 { return a, b }
func three(a int, c, d any) (any, any, error) { return fmt.Sprint(a, c), d, errors.New("e") }
func (n *node) pair(a, b int) (int, int)      { return n.n + a, b }
func (n node) vpair(a, b int) (int, int)      { return n.n + a, b }
func sum(a, b int) int                        { return a + b }
func mk(t string) *node                       { say(t); return p }

func named() (a, c int) {
	defer func() { a++ }()
	return two(x, b())
}

func ret() (int, int)  { return two(x, b()) }
func retm() (int, int) { return p.pair(x, b()) }
func assign() (a int, e error) {
	a, e = strconv.Atoi(fmt.Sprint(x, b())[:1])
	return
}

func do(name string, f func()) { reset(); fmt.Print(name, ": "); f() }

func main() {
	do("method", func() { v, w := p.pair(x, b()); fmt.Println(v, w) })
	do("value method", func() { v, w := p.vpair(x, b()); fmt.Println(v, w) })
	do("chain", func() { v, w := mk("a").pair(x, b()+say("bb")); fmt.Println(v, w) })
	do("three", func() { v, w, e := three(x, x == 1, b()); fmt.Println(v, w, e) })
	do("blank", func() { _, w := two(x, b()); v, _ := two(x, b()); fmt.Println(v, w) })
	do("spread root", func() { v, w := two(two(x, b())); fmt.Println(v, w) })
	do("spread arg", func() { v, w := two(x, sum(two(x, b()))); fmt.Println(v, w) })
	do("spread after a call", func() { v, w := two(say("a"), sum(two(say("bb"), x))); fmt.Println(v, w) })
	do("return", func() { fmt.Println(ret()) })
	do("return method", func() { fmt.Println(retm()) })
	do("named", func() { fmt.Println(named()) })
	do("atoi", func() { fmt.Println(assign()) })
	do("if", func() {
		if v, w := two(x, b()); v > 5 {
			fmt.Println(v, w)
		} else if v, w := two(x, b()); v > 0 {
			fmt.Println("else", v, w)
		}
	})
	do("else if", func() {
		if v, w := two(1, x); v > 5 {
			fmt.Println(v, w)
		} else if v, w := two(x, b()); v > 0 {
			fmt.Println("else", v, w)
		}
	})
	do("switch init", func() {
		switch v, w := two(x, b()); v {
		case 11:
			fmt.Println("11", w)
		default:
			fmt.Println("default", v, w)
		}
	})
	do("for init", func() {
		for v, w := two(x, b()); v < 13; v++ {
			fmt.Print(v, w, " ")
		}
		fmt.Println()
	})
	do("for post", func() {
		n := 0
		for v, w := 0, 0; n < 3; v, w = two(x, b()) {
			fmt.Print(v, w, " ")
			n++
		}
		fmt.Println()
	})
	do("ok map", func() { v, ok := m[x+sum(b(), 0)]; fmt.Println(v, ok) })
	do("ok map plain", func() { v, ok := m[x]; fmt.Println(v, ok) })
	do("ok map if", func() {
		if v, ok := m[x+b()]; ok {
			fmt.Println(v, ok)
		}
	})
	do("ok map cond", func() {
		if v, ok := m[x]; ok && v+x+b() > 0 {
			fmt.Println(v, ok, x)
		}
	})
	do("ok map assign", func() { var ok bool; s[1], ok = m[x+b()]; fmt.Println(s, ok) })
	do("ok recv", func() { ch <- 4; v, ok := <-pick(x, b()); fmt.Println(v, ok) })
	do("ok assert", func() { v, ok := i.(int); fmt.Println(v, ok) })
	do("ok assert call", func() { v, ok := idx(x, b()).(int); fmt.Println(v, ok) })
	do("stores", func() { s[say("a")], s[say("bb")] = two(x, b()); fmt.Println(s) })
	do("store reads", func() {
		q := []int{0, 0, 0, 0}
		k := 0
		f := func() int { k++; return k }
		q[k], q[k+1] = two(k, f())
		fmt.Println(q, k)
	})
	do("nil", func() {
		defer func() { fmt.Println(recover() != nil, x) }()
		var e *node
		v, w := two(e.n, b())
		fmt.Println(v, w)
	})
	do("closure", func() {
		k := 1
		f := func() int { k = 5; return k }
		v, w := two(k, f())
		g := func() (int, int) { return two(k, f()) }
		fmt.Println(v, w)
		fmt.Println(g())
	})
	do("var", func() {
		var v, w = two(x, b())
		var y, ok = m[x+b()-b()]
		fmt.Println(v, w, y, ok)
	})
	do("func literal argument", func() {
		v, w := func(a, c int) (int, int) { return a, c }(x, b())
		fmt.Println(v, w)
	})
	do("generic", func() { v, w := gen(x, b()); y, z := gen[int, any](x, b()); fmt.Println(v, w, y, z) })
	do("label loop", func() {
	outer:
		for k := range 3 {
			v, w := two(k+x, b())
			if v > 20 {
				break outer
			}
			fmt.Print(v, w, " ")
		}
		fmt.Println()
	})
	do("select", func() {
		ch <- 1
		select {
		case v, ok := <-pick(x, b()):
			fmt.Println(v, ok)
		}
	})
}

func gen[A, B any](a A, c B) (A, B) { return a, c }
func pick(a, c int) chan int        { fmt.Print(a, c, " "); return ch }
func idx(a, c int) any              { return a + c }
