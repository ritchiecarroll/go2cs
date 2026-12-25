// Parentheses around a variable that holds a pointer, or whose type is a type parameter: wider forms.
package main

import (
	"fmt"
	"unsafe"
)

type node struct {
	n    int
	next *node
	arr  [3]int
}

func (p *node) Bump() *node  { p.n++; return p }
func (p node) Val() int      { return p.n }
func (p *node) Self() *node  { return (p) }
func (p *node) Str() string  { return fmt.Sprint("node ", (p).n) }
func (p *node) Chain() *node { return (p).Bump().Bump() }

type valer interface{ Val() int }
type strer interface{ Str() string }
type np *node
type arr3 [3]int

var global = &node{n: 100}

func take(p *node) int { return p.n }

// 1: second names, and writes through them
func alias(p *node) string {
	a := (p)
	a.n++
	var b *node
	b = (p)
	b.n++
	c, d := (p), (a)
	c.n++
	d.n++
	(p).n++
	*(p) = node{n: (p).n + 1}
	e := *(p)
	e.n = -1
	return fmt.Sprint(p.n, a == p, b == p, c == d, e.n)
}

// 2: comparisons, conditions, switches
func compare(p, q *node) string {
	s := ""
	if (p) == (q) {
		s += "same "
	}
	if (p) != nil && nil != (q) {
		s += "set "
	}
	for i := (p); (i) != nil; i = (i).next {
		s += fmt.Sprint((i).n, " ")
	}
	switch {
	case (p) == nil:
		s += "nil"
	case (p) == (q):
		s += "q"
	default:
		s += "other"
	}
	var z *node
	return s + fmt.Sprint(" ", (z) == nil, (z) == (p))
}

// 3: arrays behind a pointer
func arrays(p *[3]int, q *arr3) string {
	(p)[0] = 7
	(q)[1] = 8
	x := (p)
	x[2] = 9
	sum := 0
	for i, v := range p {
		sum += i * v
	}
	for i := range q {
		sum += (q)[i]
	}
	s := (p)[1:]
	s[0] = 5
	return fmt.Sprint(len((p)), cap((q)), sum, *(p), *(q), (p)[:2], s)
}

// 4: calls, method values, defers, goroutines, closures
func calls(p *node) string {
	f := (p).Bump
	f()
	g := (p).Val
	h := (*node).Bump
	h((p))
	defer func() { (p).n = 0 }()
	defer take((p))
	done := make(chan *node, 1)
	go func(q *node) { done <- (q) }((p))
	r := <-done
	k := func() *node { return (p) }
	var v valer = (p)
	var st strer = (p)
	return fmt.Sprint(p.n, g(), r == p, k() == p, v.Val(), st.Str(), take((p)), (p).Self() == p, (p).Chain().n)
}

// 5: containers
func containers(p, q *node) string {
	s := []*node{(p), (q)}
	s = append(s, (p))
	m := map[*node]int{(p): 1}
	m[(q)]++
	delete(m, (q))
	a := [2]*node{(p), (q)}
	t := struct {
		a *node
		b any
	}{(p), (q)}
	ch := make(chan any, 2)
	ch <- (p)
	var i any = (q)
	pp := &(p)
	(*pp).n++
	_, isNode := i.(*node)
	return fmt.Sprint(len(s), s[2] == p, len(m), m[(p)], a[1] == q, t.a == p, t.b == any(q), (<-ch) == any(p), isNode, **pp == *p)
}

// 6: other holders of a pointer: a receiver, a global, a named result, a loop variable, a named pointer type
func (p *node) recv() (r *node, s string) {
	r = (p)
	x := (global)
	x.n++
	for _, e := range []*node{(p), (r)} {
		y := (e)
		y.n++
	}
	var n np = (p)
	m := (n)
	m.n++
	u := unsafe.Pointer((p))
	return (r), fmt.Sprint(p.n, global.n, (*node)(u) == p, (*node)((n)) == (p))
}

// 7: type parameters
func same[T any](v T) T               { x := (v); return (x) }
func eq[T comparable](a, b T) bool    { return (a) == (b) }
func boxed[T any](v T) any            { return (v) }
func ptrOf[T any](p *T) *T            { q := (p); return (q) }
func deref[T any](p *T) T             { return *(p) }
func viaPtr[P ~*node](p P) int        { x := (p); (*node)((x)).n++; return (*node)((x)).n }
func not[B ~bool](b B) B              { return !(b) }
func call[F ~func() int](f F) int     { return (f)() }
func idx[S ~[]E, E any](s S, i int) E { return (s)[i] }
func sendTo[C ~chan int](c C)         { (c) <- 4 }
func pair[T any](v T) (T, []T)        { return (v), []T{(v), (v)} }
func strOf[T strer](v T) string       { return (v).Str() }

func generic(p *node) string {
	c := make(chan int, 1)
	sendTo(c)
	one, two := pair((p))
	return fmt.Sprint(same((p)) == p, same(3), eq((p), (p)), eq("a", "b"), boxed((p)) == any(p), ptrOf((p)) == p, deref((p)).n,
		viaPtr((p)), not(true), call(func() int { return 6 }), idx([]int{1, 2}, 1), <-c, one == p, len(two), strOf((p)))
}

func main() {
	a := &node{n: 1}
	b := &node{n: 10, next: a}
	fmt.Println(1, alias(a), a.n)
	fmt.Println(2, compare(b, b), compare(a, b), compare(nil, a))
	arr := [3]int{1, 2, 3}
	arr2 := arr3{4, 5, 6}
	fmt.Println(3, arrays(&arr, &arr2), arr, arr2)
	fmt.Println(4, calls(a), a.n)
	fmt.Println(5, containers(a, b), a.n)
	r, s := b.recv()
	fmt.Println(6, r == b, s, b.n)
	fmt.Println(7, generic(a), a.n)
}
