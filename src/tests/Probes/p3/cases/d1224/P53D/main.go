// More holders of a pointer and of a type parameter's value, in parentheses.
package main

import "fmt"

type node struct {
	n    int
	next *node
	arr  [3]int
}

func (p *node) Bump() *node { p.n++; return p }

type inner struct{ k int }
type outer struct {
	*inner
	n *node
}

type Box[T any] struct{ v T }

func (b *Box[T]) Get() *Box[T] { return (b) }
func (b *Box[T]) Set(v T)      { (b).v = (v) }

// 1: pointers to an int, a slice, a map, a pointer, a string, a func
func kinds(pi *int, ps *[]int, pm *map[string]int, pp **node, pstr *string, pf *func() int) string {
	*(pi)++
	*(pi) += 2
	a := (pi)
	*a *= 2
	*(ps) = append(*(ps), *(pi))
	(*(ps))[0] = 9
	(*(pm))["k"] = len(*(ps))
	b := (pp)
	(*b).n++
	*(pp) = &node{n: (**(pp)).n + 10}
	c := (pstr)
	*c += "!"
	return fmt.Sprint(*(pi), *(ps), *(pm), (*(pp)).n, *(pstr), (*(pstr))[0], (*(pf))(), a == pi, b == pp, c == (pstr))
}

// 2: locals, shadows, swaps, loops
func locals(head *node) string {
	l := &node{n: 1}
	a := (l)
	a.n++
	n := new(node)
	b := (n)
	b.n = 5
	p, q := (l), (n)
	p, q = (q), (p)
	*(p), *(q) = *(q), *(p)
	s := fmt.Sprint(l.n, n.n, p == n, q == l, " ")
	{
		l := (l)
		l.n += 10
	}
	if x := (head); (x) != nil {
		x.n++
	}
	for c := (head); (c) != nil; c = (c).next {
		(c).n += 100
		(c).arr[1]++
	}
	for (head).n < 110 {
		(head).n++
	}
	(l).n, (n).n = (n).n, (l).n
	(l).next = (n)
	t := (l).next
	t.n++
	return s + fmt.Sprint(l.n, n.n, head.n, head.arr, l.next == n)
}

// 3: a type switch's variable, an embedded pointer, a deferred and a spawned method call, a method expression
func more(i any, o *outer) (s string) {
	switch v := i.(type) {
	case *node:
		x := (v)
		x.n++
		s += fmt.Sprint("node ", (v).n, " ")
	case *inner, *outer:
		s += fmt.Sprint((v) != nil, " ")
	}
	(o).k++
	e := (o).inner
	e.k++
	m := (o).n
	defer (m).Bump()
	done := make(chan bool)
	go func() { (m).Bump(); done <- true }()
	<-done
	(*node).Bump((m))
	var a, b any = (m), (o)
	return s + fmt.Sprint(o.k, m.n, a == any((m)), b == any((m)))
}

// 4: type parameters
type number interface{ ~int | ~float64 }

func set[T any](p *T, v T)                               { *(p) = (v) }
func swap[T any](a, b *T)                                { *(a), *(b) = *(b), *(a) }
func sum[N number](a, b N) N                             { return (a) + (b)*(a) - -(b) }
func less[N number](a, b N) bool                         { return (a) < (b) }
func join[S ~string](a, b S) S                           { return (a) + (b) }
func at[S ~[]E, E any](s S, i int) (E, int)              { return (s)[(i)], len((s)) }
func put[M ~map[K]V, K comparable, V any](m M, k K, v V) { (m)[(k)] = (v) }
func grow[S ~[]E, E any](s S, v E) S                     { return append((s), (v)) }
func conv[T any](v T) (int, bool)                        { n, ok := any((v)).(int); return n, ok }
func each[S ~[]E, E any](s S) (n int) {
	for range s {
		n++
	}
	return
}
func later[T any](v T) (r []T) {
	defer func() { r = append(r, (v)) }()
	f := func() T { return (v) }
	return []T{f()}
}
func recvFrom[C ~chan E, E any](c C) E { return <-(c) }
func zero[T any]() T                   { var z T; return (z) }
func kindOf[T any](v T) string {
	switch any((v)).(type) {
	case int:
		return "int"
	case *node:
		return "*node"
	}
	return fmt.Sprintf("%T", (v))
}

func generic(p *node) string {
	x, y := 1, 2
	set(&x, 5)
	swap(&x, &y)
	m := map[string]int{}
	put(m, "a", 3)
	e, n := at([]string{"a", "b"}, 1)
	c := make(chan *node, 1)
	c <- p
	bx := &Box[*node]{}
	(bx).Set((p))
	k, ok := conv(7)
	return fmt.Sprint(x, y, sum(2, 3), sum(1.5, 2), less(1, 2), join("a", "b"), e, n, m, grow([]int{1}, 2), k, ok, each([]int{1, 2, 3}),
		later(4), recvFrom(c) == p, zero[*node]() == nil, zero[int](), kindOf(p), kindOf(1), kindOf("s"), (bx).Get().v == (p), bx.Get() == (bx))
}

func main() {
	i, s, m, str := 1, []int{0}, map[string]int{}, "s"
	nd := &node{n: 1}
	f := func() int { return 42 }
	fmt.Println(1, kinds(&i, &s, &m, &nd, &str, &f), i, s, m, nd.n, str)
	head := &node{n: 1, next: &node{n: 2}}
	fmt.Println(2, locals(head), head.n, head.next.n)
	o := &outer{&inner{1}, &node{n: 1}}
	fmt.Println(3, more(&node{n: 5}, o), more(o, o), more(&inner{}, o), o.k, o.n.n)
	fmt.Println(4, generic(nd))
}
