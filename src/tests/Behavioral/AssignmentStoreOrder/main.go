// The two phases of Go's assignment: every operand on the left and every expression on the right is evaluated first, and
// then the stores happen from left to right. A := that reuses a variable must not let a later call see the new value, and
// a store that panics must keep the stores before it.
package main

import (
	"fmt"
	"strings"
)

type point struct{ x, y int }

type stack struct {
	items []int
	top   *point
}

func (s *stack) pop() (v int) {
	v, s.items = s.items[len(s.items)-1], s.items[:len(s.items)-1]
	return
}

func recovered(f func()) (msg string) {
	defer func() { msg = fmt.Sprint(recover()) }()
	f()
	return "no panic"
}

func bump(p *int) int { *p += 10; return *p }

// A := that reuses a variable evaluates its whole right side before it stores anything.
func reuseInt() {
	x := 0
	next := func() int { x++; return x }
	x, y := next(), next()
	fmt.Println("both calls", x, y)
	x, z := 100, next()
	fmt.Println("later call reads the old value", x, z)
	x, a, b := next(), next(), next()
	fmt.Println("three", x, a, b)
	w, x := next(), 5
	fmt.Println("reused last", w, x)
	x, d := next()*2, x > 0 && next() > 0
	fmt.Println("inside an expression", x, d)
}

func reuseAddress() {
	n := 1
	p := &n
	n, m := 50, bump(p)
	fmt.Println("through a pointer", n, m)
	n, k := bump(&n), bump(&n)
	fmt.Println("address in the call", n, k)
}

func reuseString() {
	s := "a"
	add := func() string { s += "b"; return s }
	s, t := add(), add()
	fmt.Println("strings", s, t)
	s, n := "new", len(add())
	fmt.Println("literal then call", s, n)
	n, u := len(add()), "lit"
	fmt.Println("int then literal", n, u, s)
	s, first := s[1:], s[0]
	fmt.Println("shift", s, string(first))
	head, s := s[:1], strings.ToUpper(s)
	fmt.Println("split", head, s)
	s, rest := strings.TrimSpace(s), s+"!"
	fmt.Println("plain read", s, rest)
}

func reuseOther() {
	var err error
	check := func() bool { return err == nil }
	err, ok := fmt.Errorf("bad"), check()
	fmt.Println("error", err, ok)
	f := 1.5
	double := func() float64 { f *= 2; return f }
	f, g := double(), double()
	fmt.Println("float", f, g)
	pt := point{1, 2}
	move := func() point { pt.x++; return pt }
	pt, old := move(), move()
	fmt.Println("struct", pt, old)
	var fn func() int
	call := func() int {
		if fn == nil {
			return -1
		}
		return fn()
	}
	fn, r := func() int { return 7 }, call()
	fmt.Println("func", fn(), r)
	i := 1
	get := func() int { return i }
	i, h, j := 9, func() string { return "h" }, get()
	fmt.Println("func in the middle", i, h(), j)
	c := make(chan int)
	go func() { c <- i }()
	i, v := 20, <-c
	fmt.Println("receive", i, v)
}

func reuseResult(n int) (res int, err error) {
	defer func() { fmt.Println("deferred sees", res) }()
	fail := func() int { panic("late") }
	defer func() { recover() }()
	res = n
	res, extra := n*2, fail()
	return res, fmt.Errorf("%d", extra)
}

func blankTargets() {
	n := 1
	get := func() int { return n }
	n, _ = 5, get()
	seen := 0
	see := func() int { seen = n; return n }
	n, _ = 6, see()
	fmt.Println("blank", n, seen)
	xs := []int{1, 2}
	_, xs[0] = get(), 9
	n, _, xs[1] = 7, get(), see()
	fmt.Println("blank and element", n, seen, xs)
}

var counter int

func count() int { counter++; return counter }

var atPackageLevel = func() string {
	a := 1
	up := func() int { a++; return a }
	a, b := up(), up()
	return fmt.Sprint("package level ", a, b)
}

// The stores of an assignment happen left to right, so a store that panics keeps the ones before it.
func storesInOrder() {
	x := []int{1, 2, 3}
	fmt.Println(recovered(func() { x[1], x[3] = 4, 5 }), x)
	fmt.Println(recovered(func() { x[3], x[0] = 6, 7 }), x)
	i := 0
	fmt.Println(recovered(func() { i, x[5] = 9, 9 }), i)
	var p *point
	fmt.Println(recovered(func() { x[2], p.x = 8, 1 }), x)
	var m map[string]int
	ok := false
	fmt.Println(recovered(func() { ok, m["k"] = true, 1 }), ok)
	q := &point{1, 2}
	fmt.Println(recovered(func() { q.x, q.y, p.y = 10, 20, 30 }), *q)
	s := "old"
	fmt.Println(recovered(func() { s, x[4] = "new", 0 }), s)
	var arr [3]int
	at := 3
	fmt.Println(recovered(func() { arr[0], arr[at] = 1, 1 }), arr)
}

func stillSimultaneous() {
	a, b := 1, 2
	a, b = b, a
	xs := []int{1, 2, 3}
	xs[0], xs[2] = xs[2], xs[0]
	i := 0
	i, xs[i] = 1, 20
	st := &stack{items: []int{1, 2, 3}, top: &point{1, 2}}
	fmt.Println(a, b, xs, i, st.pop(), st.pop(), st.items)
	st.top.x, st.top.y = st.top.y, st.top.x
	st.top, st.top.x = &point{7, 7}, 99
	fmt.Println(*st.top)
	fib := func(n int) int {
		p, q := 0, 1
		for ; n > 0; n-- {
			p, q = q, p+q
		}
		return p
	}
	fmt.Println(fib(20))
}

func main() {
	reuseInt()
	reuseAddress()
	reuseString()
	reuseOther()
	fmt.Println(reuseResult(3))
	blankTargets()
	counter, _ = count(), count()
	fmt.Println(counter, atPackageLevel())
	storesInOrder()
	stillSimultaneous()
}
