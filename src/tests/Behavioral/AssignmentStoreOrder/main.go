// Go evaluates every expression on the right of an assignment before it stores anything, so a := that reuses a variable
// must not let a later call see the new value.
package main

import (
	"fmt"
	"strings"
)

type point struct{ x, y int }

type counter struct{ n int }

func (c *counter) inc() int { c.n++; return c.n }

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

var calls int

func count() int { calls++; return calls }

var atPackageLevel = func() string {
	a := 1
	up := func() int { a++; return a }
	a, b := up(), up()
	return fmt.Sprint("package level ", a, b)
}

func total(xs []int) (sum int) {
	for _, x := range xs {
		sum += x
	}
	return
}

// No function literal names the variable here: the method value and the slice hold its address.
func reachedByAddress() {
	c := counter{1}
	inc := c.inc
	c, n := counter{10}, inc()
	fmt.Println("method value", c, n)
	arr := [3]int{1, 2, 3}
	window := arr[:]
	arr, sum := [3]int{7, 8, 9}, total(window)
	fmt.Println("array slice", arr, sum, window)
}

// The caller reads a named result after the panic, and nothing else in the function reaches it.
func resultAfterPanic(n int) (res int, err error) {
	fail := func() int { panic("late") }
	defer func() { recover() }()
	res = n
	res, extra := n*2, fail()
	return res, fmt.Errorf("%d", extra)
}

func first[T comparable](xs []T, want T, next func() T) (T, bool) {
	cur := xs[0]
	matches := func() bool { return cur == want }
	cur, matched := next(), matches()
	return cur, matched
}

func moreTypes() {
	var small uint8 = 250
	step := func() uint8 { small += 3; return small }
	small, b, c, d, e, f, g, h, i := step(), step(), step(), step(), step(), step(), step(), step(), step()
	fmt.Println("nine", small, b, c, d, e, f, g, h, i)
	var err error = fmt.Errorf("start")
	text := func() string { return err.Error() }
	err, was := nil, text()
	fmt.Println("nil error", err, was)
	var v any = 1
	get := func() any { return v }
	v, old := "text", get()
	fmt.Println("any", v, old)
	m := map[string]int{"k": 1}
	look := func() int { return m["k"] }
	m, k := map[string]int{"k": 2}, look()
	fmt.Println("map", m, k)
	fmt.Println(first([]string{"q"}, "q", func() string { return "w" }))
}

func inLoops() {
	for i := range 2 {
		s := fmt.Sprint(i)
		add := func() string { s += "-"; return s }
		s, t := add(), add()
		func() {
			s, u := s+"in", add()
			fmt.Println("shadowed", s, u)
		}()
		fmt.Println("loop", s, t)
	}
	depth := 1
	var down func(int) int
	down = func(n int) int {
		if n == 0 {
			return depth
		}
		depth, below := n, down(n-1)
		return depth*10 + below
	}
	depth, r := down(1), down(2)
	fmt.Println("recursive", depth, r)
}

// A variadic parameter that a function literal captures and a := reuses.
func variadic(xs ...int) {
	see := func() int { return xs[0] }
	xs, x := []int{5}, see()
	fmt.Println("variadic", xs, x, see())
}

func variadicLiterals() {
	lit := func(n int, xs ...string) {
		add := func() { xs = append(xs, "x") }
		add()
		xs, size := xs[1:], len(xs)
		add()
		fmt.Println("variadic literal", n, xs, size)
	}
	lit(1, "p", "q")
	func(xs ...int) {
		see := func() int { return xs[0] }
		xs, x := []int{5}, see()
		fmt.Println("called in place", xs, x)
	}(1, 2)
}

// An = reads every location on the left before it stores: a call in a later target sees the old values, and a panic
// there comes before any store.
func laterTargets() {
	x := []int{1, 2, 3}
	at := func() int { return x[0] }
	x[0], x[at()] = 2, 50
	fmt.Println("call in a later index", x)
	func() {
		defer func() { recover() }()
		var none [][]int
		x[0], none[len(x)][0] = 100, 200
	}()
	fmt.Println("panic in a later index", x)
}

type node struct {
	val  int
	next *node
}

// The later expression makes no call: it reads the variable through a pointer or a slice taken earlier.
func readBack() {
	x := 1
	p := &x
	x, a := 2, *p
	fmt.Println("dereference", x, a, *p)
	n := node{val: 1}
	q := &n
	n, b := node{val: 5}, q.val
	fmt.Println("field", n.val, b, q.val)
	arr := [3]byte{'a', 'b', 'c'}
	view, whole := arr[:], &arr
	arr, c := [3]byte{'d', 'e', 'f'}, view[1]
	arr, d := [3]byte{'g', 'h', 'i'}, whole[2]
	arr, s := [3]byte{'j', 'k', 'l'}, string(view)
	arr, copied := [3]byte{'m', 'n', 'o'}, [3]byte(view)
	fmt.Println("elements", string(arr[:]), string(c), string(d), s, string(copied[:]))
	list := &node{1, nil}
	head := &list
	list, v := &node{2, list}, (*head).val
	fmt.Println("list", list.val, list.next.val, v)
	pp := &p
	y := 9
	p, e := &y, **pp
	fmt.Println("pointer", *p, e)
	x, _ = 7, *head
	fmt.Println("blank", x)
}

func read(p *int) int { return *p }

type inner struct {
	n    int
	tags [3]byte
}

func (i *inner) bump() int { i.n++; return i.n }

type outer struct {
	in  inner
	all [2]inner
}

// The pointer or the slice leads to a field or an array element of the variable, not to the whole of it.
func readBackPart() {
	n := node{val: 1}
	p := &n.val
	n, a := node{val: 2}, *p
	fmt.Println("field", n.val, a)
	n, b := node{val: 3}, read(p)
	fmt.Println("field through a call", n.val, b)
	i := inner{4, [3]byte{'a', 'b', 'c'}}
	tags, view := &i.tags, i.tags[:]
	i, c := inner{5, [3]byte{'d', 'e', 'f'}}, tags[1]
	i, d := inner{6, [3]byte{'g', 'h', 'i'}}, view[2]
	i, s := inner{7, [3]byte{'j', 'k', 'l'}}, string(view)
	fmt.Println("array field", i.n, string(c), string(d), s, string(i.tags[:]))
	o := outer{in: inner{n: 8}, all: [2]inner{{n: 9}, {n: 10}}}
	deep, elem, bump := &o.in.tags[0], &o.all[1].n, o.all[0].bump
	o, e := outer{in: inner{n: 11, tags: [3]byte{'m'}}}, *deep
	o, f := outer{all: [2]inner{{n: 12}, {n: 13}}}, *elem
	o, g := outer{all: [2]inner{{n: 14}, {n: 15}}}, bump()
	fmt.Println("deeper", o, e, f, g)
}

// An append and a copy read a slice's elements, and write into its array.
func builtins() {
	buf := [4]byte{'m', 'n', 'o', 'p'}
	whole := buf[:]
	buf, a := [4]byte{'q', 'r', 's', 't'}, append([]byte(nil), whole...)
	fmt.Println("append", string(buf[:]), string(a))
	buf, b := [4]byte{'u', 'v', 'w', 'x'}, append(whole[:1], '!')
	fmt.Println("append in place", string(buf[:]), len(b))
	buf, c := [4]byte{'a', 'b', 'c', 'd'}, copy(whole, "zz")
	fmt.Println("copy to", string(buf[:]), c)
	to := make([]byte, 4)
	buf, d := [4]byte{'e', 'f', 'g', 'h'}, copy(to, whole)
	fmt.Println("copy from", string(buf[:]), d, string(to))
}

func throughCore[S ~[]byte, P ~*[3]byte, B []byte | string, Q ~*int](q Q, cast func([]byte) (S, B), at func(*[3]byte) P) {
	arr := [3]byte{'a', 'b', 'c'}
	view, text := cast(arr[:])
	whole := at(&arr)
	arr, c := [3]byte{'d', 'e', 'f'}, view[1]
	arr, d := [3]byte{'g', 'h', 'i'}, whole[2]
	arr, s := [3]byte{'j', 'k', 'l'}, string(view)
	arr, e := [3]byte{'m', 'n', 'o'}, text[0]
	arr, t := [3]byte{'p', 'q', 'r'}, string(text)
	fmt.Println("type parameters", string(arr[:]), string(c), string(d), s, string(e), t, *q)
}

func arrayCores[A ~[3]byte](arr, next, last A) {
	view, p := arr[:], &arr[2]
	arr, c := next, view[1]
	arr, d := last, *p
	fmt.Println("array type parameter", string(arr[:]), string(c), string(d))
}

func main() {
	reuseInt()
	reuseAddress()
	reuseString()
	reuseOther()
	fmt.Println(reuseResult(3))
	blankTargets()
	calls, _ = count(), count()
	fmt.Println(calls, atPackageLevel())
	reachedByAddress()
	fmt.Println(resultAfterPanic(3))
	moreTypes()
	inLoops()
	variadic(1, 2)
	variadicLiterals()
	laterTargets()
	readBack()
	readBackPart()
	builtins()
	one := 1
	throughCore(&one, func(b []byte) ([]byte, []byte) { return b, b }, func(p *[3]byte) *[3]byte { return p })
	arrayCores([3]byte{'a', 'b', 'c'}, [3]byte{'g', 'h', 'i'}, [3]byte{'d', 'e', 'f'})
	blanks()
}
