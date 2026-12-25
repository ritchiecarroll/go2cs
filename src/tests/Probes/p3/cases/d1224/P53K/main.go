// Targets, nested parentheses, and operators in front of a name in parentheses.
package main

import "fmt"

type node struct {
	n    int
	next *node
}

type number interface{ ~int | ~float64 }

func count[N number](v N) N {
	(v)++
	(v) += 2
	(v) = (v) * 2
	w := -(v)
	x := - -(v)
	y := +(v)
	return (v) + w + x + y
}

func bits[I ~int | ~uint8](v I) I { return ^(v)&^(v)<<1 | (v)>>1 }
func not[B ~bool](b B) B          { return !(b) || !!(b) }
func send[C ~chan E, E any](c C, v E) E {
	(c) <- (v)
	return <-(c)
}
func addr[T any](v T) *T { return &(v) }

func targets(p, q *node, ps []*node) string {
	var r *node
	(r) = (p)
	(r).n++
	for _, (r) = range ps {
		(r).n += 10
	}
	var i int
	for i, (r) = range ps {
		(r).n += i
	}
	(p), (q) = (q), (p)
	(p).next, (q).next = (q), (p)
	*(p) = node{n: (p).n + 100, next: (p).next}
	t := (p)
	t.n++
	u := ((q).next)
	u.n++
	pp := &(r)
	(*pp).n++
	if v := (p); v != nil && (v).next != nil {
		(v).next.n++
	}
	return fmt.Sprint(p.n, q.n, r.n, r == ps[len(ps)-1], t == p, u == p, *pp == r)
}

func main() {
	a, b, c := &node{n: 1}, &node{n: 2}, &node{n: 3}
	fmt.Println(1, count(3), count(1.5), bits(6), bits(uint8(200)), not(true), not(false), send(make(chan int, 1), 7), *addr(5), *addr(a) == a)
	fmt.Println(2, targets(a, b, []*node{a, c}), a.n, b.n, c.n)
}
