package main

import "fmt"

// A range clause and a select's receive store into a target that exists as an assignment does: the target's calls run,
// then its variables are read. Each target here holds a call that changes a variable the target reads.

var (
	at    int
	trace string
)

func f(k int) int { trace += fmt.Sprint("f", k, " "); at++; return k }

type holder struct {
	n  int
	s  [][]int
	a  [4][6]int
	m  map[int]map[int]int
	sa [][2]int
	an []any
	p  *holder
}

func (c *holder) next() int     { c.n++; return c.n }
func (c *holder) self() *holder { trace += "self "; at++; return c }

func newHolder() *holder {
	at, trace = 0, ""
	c := &holder{m: map[int]map[int]int{}, sa: make([][2]int, 8), an: make([]any, 8)}
	for k := range 8 {
		c.s = append(c.s, make([]int, 6))
		c.m[k] = map[int]int{}
	}
	c.p = c
	return c
}

func seq1(yield func(int) bool)      { _ = yield(5) && yield(6) }
func seq2(yield func(int, int) bool) { _ = yield(5, 7) && yield(6, 8) }

func store(name string, do func(c *holder)) {
	c := newHolder()
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Print("panic ", r, " ")
			}
		}()
		do(c)
	}()
	fmt.Print(name, ": ", trace, at, " ", c.n)
	for x := range c.s {
		for y := range c.s[x] {
			if e := c.s[x][y]; e != 0 {
				fmt.Print(" s", x, y, "=", e)
			}
		}
		for y, e := range c.m[x] {
			fmt.Print(" m", x, y, "=", e)
		}
		if c.sa[x] != [2]int{} {
			fmt.Print(" sa", x, c.sa[x])
		}
		if c.an[x] != nil {
			fmt.Print(" an", x, c.an[x])
		}
	}
	if c.a != [4][6]int{} {
		fmt.Print(" a", c.a)
	}
	fmt.Println()
}

func targetsWithCalls() {
	store("int", func(c *holder) {
		for c.s[at][f(1)] = range 3 {
		}
	})
	store("int plus", func(c *holder) {
		for c.s[2][at+f(1)] = range 3 {
		}
	})
	store("int method", func(c *holder) {
		for c.s[c.n][c.next()] = range 3 {
		}
	})
	store("int array", func(c *holder) {
		for c.a[c.n][c.next()] = range 3 {
		}
	})
	store("int map", func(c *holder) {
		for c.m[c.n][c.next()] = range 3 {
		}
	})
	store("int body", func(c *holder) {
		for c.s[c.n][c.next()] = range 3 {
			c.n += 0
			trace += "b "
		}
	})
	store("int any", func(c *holder) {
		for c.an[at+f(1)] = range 3 {
		}
	})
	store("slice key", func(c *holder) {
		for c.s[at][f(1)] = range []string{"a", "b"} {
		}
	})
	store("slice val", func(c *holder) {
		for _, c.s[at][f(1)] = range []int{7, 8} {
		}
	})
	store("slice both", func(c *holder) {
		for c.s[at][f(1)], c.s[at][f(2)] = range []int{7, 8} {
		}
	})
	store("slice both n", func(c *holder) {
		for c.n, c.s[c.n][f(2)] = range []int{7, 8} {
		}
	})
	store("slice both n2", func(c *holder) {
		for c.s[at][f(2)], c.n = range []int{7, 8} {
		}
	})
	store("slice both n3", func(c *holder) {
		for c.n, c.s[c.n][c.next()] = range []int{2, 1} {
		}
	})
	store("slice both n4", func(c *holder) {
		for c.s[c.n][c.next()], c.n = range []int{2, 1} {
		}
	})
	store("slice both n5", func(c *holder) {
		for c.s[c.next()][c.n], c.s[c.next()][c.n] = range []int{2, 1} {
		}
	})
	store("slice both n6", func(c *holder) {
		for c.s[c.n][0], c.s[c.n][c.next()] = range []int{2, 1} {
		}
	})
	store("slice both n7", func(c *holder) {
		for c.self().n, c.s[c.n][3] = range []int{2, 1} {
		}
	})
	store("slice both n8", func(c *holder) {
		for c.self().n, c.self().s[c.n][3] = range []int{2, 1} {
		}
	})
	store("slice both n9", func(c *holder) {
		for at, c.s[at][f(3)] = range []int{2, 1} {
		}
	})
	store("slice both n10", func(c *holder) {
		for c.s[at][f(3)], at = range []int{2, 1} {
		}
	})
	store("array val", func(c *holder) {
		for _, c.sa[at][f(0)] = range [2]int{7, 8} {
		}
	})
	store("array elem", func(c *holder) {
		for _, c.sa[at+f(0)] = range [2][2]int{{7, 8}, {1, 2}} {
		}
	})
	store("array elem2", func(c *holder) {
		for c.n, c.sa[c.n+c.next()] = range [2][2]int{{7, 8}, {1, 2}} {
		}
	})
	store("array any", func(c *holder) {
		for _, c.an[at+f(0)] = range [2][2]int{{7, 8}, {1, 2}} {
		}
	})
	store("string", func(c *holder) {
		x := make([][3]rune, 8)
		for c.s[at][f(1)], x[at][f(2)] = range "ab" {
		}
		trace += fmt.Sprint(x)
	})
	store("string 1", func(c *holder) {
		for c.s[at][f(1)] = range "ab" {
		}
	})
	store("map", func(c *holder) {
		for c.s[at][f(1)], c.s[at][f(2)] = range map[int]int{3: 4} {
		}
	})
	store("map 1", func(c *holder) {
		for c.s[at][f(1)] = range map[int]int{3: 4} {
		}
	})
	store("map 2", func(c *holder) {
		for _, c.s[at][f(1)] = range map[int]int{3: 4} {
		}
	})
	store("chan", func(c *holder) {
		ch := make(chan int, 2)
		ch <- 5
		ch <- 6
		close(ch)
		for c.s[at][f(1)] = range ch {
		}
	})
	store("seq1", func(c *holder) {
		for c.s[at][f(1)] = range seq1 {
		}
	})
	store("seq2", func(c *holder) {
		for c.s[at][f(1)], c.s[at][f(2)] = range seq2 {
		}
	})
	store("seq2 1", func(c *holder) {
		for c.s[at][f(1)] = range seq2 {
		}
	})
	store("seq2 2", func(c *holder) {
		for _, c.s[at][f(1)] = range seq2 {
		}
	})
	store("select", func(c *holder) {
		ch := make(chan int, 2)
		ch <- 5
		select {
		case c.s[at][f(1)] = <-ch:
		}
		ch <- 6
		select {
		case c.s[at][f(1)] = <-ch:
		default:
		}
	})
	store("select ok", func(c *holder) {
		ch := make(chan int, 2)
		ch <- 5
		var ok bool
		select {
		case c.s[at][f(1)], ok = <-ch:
			trace += fmt.Sprint(ok)
		}
	})
	store("nil c", func(c *holder) {
		c.p = nil
		for c.p.s[f(1)][f(2)] = range 2 {
		}
	})
	store("nil arr", func(c *holder) {
		c.p = nil
		for c.p.a[f(1)][f(2)] = range 2 {
		}
	})
	store("nil arr2", func(c *holder) {
		c.p = nil
		for c.n, c.p.a[f(1)][f(2)] = range []int{2, 1} {
		}
	})
	store("deref", func(c *holder) {
		p := &c.n
		q := new(int)
		sw := func(x *int) *int { p = q; return x }
		for *sw(p) = range 3 {
		}
		trace += fmt.Sprint(*q)
	})
	store("deref2", func(c *holder) {
		p := &c.n
		q := new(int)
		sw := func() int { p = q; return 1 }
		for *p, c.s[1][sw()] = range []int{4, 5} {
		}
		trace += fmt.Sprint(*q)
	})
	store("field", func(c *holder) {
		d := newHolder()
		e := c
		sw := func() int { c = d; return 1 }
		for c.n, c.s[1][sw()] = range []int{4, 5} {
		}
		c = e
		trace += fmt.Sprint(d.n, d.s)
	})
	store("receive", func(c *holder) {
		index := make(chan int, 2)
		index <- 3
		index <- 4
		for c.s[2][<-index] = range 2 {
		}
	})
	store("seq2 at", func(c *holder) {
		for at, c.s[1][at-5] = range seq2 {
		}
	})
	store("seq2 at call", func(c *holder) {
		for at, c.s[1][at-5+f(0)] = range seq2 {
		}
	})
	store("generic", func(c *holder) {
		fill(c.s[2], []int{7, 8}, func() int { return f(1) })
		fillMap(c.m[2], map[int]int{3: 4}, func() int { return f(1) })
	})
	store("captured", func(c *holder) {
		var get []func() int
		for c.s[at][f(1)] = range 3 {
			row := at
			get = append(get, func() int { return row })
		}
		for _, g := range get {
			trace += fmt.Sprint(g(), " ")
		}
	})
	store("narrow", func(c *holder) {
		b := make([]uint8, 6)
		for b[at+f(1)] = range 3 {
		}
		trace += fmt.Sprint(b)
	})
	store("select both", func(c *holder) {
		ch := make(chan [2]int, 1)
		ch <- [2]int{5, 6}
		oks := make([]bool, 8)
		select {
		case c.sa[at+f(1)], oks[at+f(2)] = <-ch:
		}
		trace += fmt.Sprint(oks)
	})
	store("select read by the call", func(c *holder) {
		ch := make(chan int, 1)
		ch <- 5
		oks, received := make([]bool, 8), false
		pick := func() int {
			if received {
				return 1
			}
			return 2
		}
		select {
		case c.s[at][pick()], received = <-ch:
		}
		ch <- 3
		select {
		case at, oks[at+f(1)] = <-ch:
		}
		trace += fmt.Sprint(received, oks)
	})
	store("select blank", func(c *holder) {
		ch := make(chan int, 1)
		ch <- 5
		oks := make([]bool, 8)
		select {
		case _, oks[at+f(2)] = <-ch:
			trace += "body "
		}
		trace += fmt.Sprint(oks)
	})
	store("select map", func(c *holder) {
		ch := make(chan int, 1)
		ch <- 5
		select {
		case c.m[at][f(3)] = <-ch:
			at += 10
		}
	})
	store("label", func(c *holder) {
	out:
		for c.s[at][f(1)] = range 5 {
			for c.s[at][f(2)] = range 5 {
				if at > 4 {
					break out
				}
				continue out
			}
		}
	})
}

func fill[S ~[]E, E any](s S, from []E, index func() int) {
	for _, s[at+index()] = range from {
	}
}

func fillMap[M ~map[K]V, K comparable, V any](m, from M, index func() K) {
	for _, m[index()] = range from {
	}
}
