package main

import (
	"fmt"
	"unsafe"
)

type node struct {
	n    int
	a    [3]int
	next *node
}

type Box[T any] struct{ v T }

func line(n int, vs ...any) { fmt.Println(append([]any{n}, vs...)...) }

func try(n int, f func()) {
	defer func() { line(n, "panic:", recover() != nil) }()
	f()
}

func inc(p *node)       { p.n++ }
func (p *node) Inc()    { p.n++ }
func (p node) Val() int { return p.n }

// k1: the receiver re-addressed, called on an addressable value and on a pointer
func (p *node) self() *node { return &*p }

// k2: a generic receiver
func (b *Box[T]) self() *Box[T] { return &*b }
func (b *Box[T]) set(v T)       { (&*b).v = v }

// k3: an array parameter, the write goes through
func arr(p *[3]int) *[3]int { q := &*p; q[0] = 5; return &*p }

// k4: the parameter is assigned after
func reassign(p, other *node) int {
	q := &*p
	p = other
	r := &*p
	return q.n*10 + r.n
}

// k5: the parameter is assigned itself
func selfAssign(p *node) int { p = &*p; p.n++; return p.n }

// k6: held in an interface
func held(p *node) bool { var i any = &*p; return i == any(p) }

// k7: a closure in a method over the receiver
func (p *node) later() func() *node { return func() *node { return &*p } }

// k8: unsafe
func raw(p *node) bool { return uintptr(unsafe.Pointer(&*p)) == uintptr(unsafe.Pointer(p)) }

// k9: a loop init and an if init
func walk(p *node) (s int) {
	for q := &*p; q != nil; q = q.next {
		s += q.n
	}
	if q := &*p; q.n > 0 {
		s += 1000
	}
	return
}

// k10: a map key, a channel value, two results
func keyed(p, q *node) (int, *node, *node) {
	m := map[*node]int{&*p: 1}
	m[p]++
	c := make(chan *node, 1)
	c <- &*q
	return m[&*p], <-c, &*p
}

// k11: a field's address and an element's address through the parameter, not re-addressed
func field(p *node) *int  { return &(*p).n }
func elem(p *[3]int) *int { return &(*p)[1] }

// k12: a value method through the re-addressed pointer, and a copy
func copyOf(p *node) (int, node) { c := *&*p; c.n = 99; return (&*p).Val(), c }

// k13: deferred and spawned methods
func deferred(p *node) { defer (&*p).Inc(); p.n *= 3 }
func spawned(p *node)  { c := make(chan bool); go func() { (&*p).Inc(); c <- true }(); <-c }

// k14: compared with nil, and through two pointers
func notNil(p *node) bool       { return &*p != nil }
func two(pp **node) *node       { return &**pp }
func twoOuter(pp **node) **node { return &*pp }

// k15: a variadic parameter's element and a slice parameter's element
func each(ps ...*node) (s int) {
	for i := range ps {
		inc(&*ps[i])
		s += ps[i].n
	}
	return
}

// k16: a parameter used both ways, lowered callee
func bump(p *int)     { *p += 1 }
func both(p *int) int { bump(p); bump(&*p); *p += 1; return *p }

// k17: a struct parameter's pointer field
func viaField(h struct{ p *node }) *node { return &*h.p }

// k18: a named result
func result(p *node) (r *node, ok bool) { r, ok = &*p, &*p == p; return }

func main() {
	v := node{n: 1}
	p := &v
	line(1, v.self() == p, p.self() == &v, p.self().n)
	b := Box[int]{1}
	b.self().v = 7
	b.set(b.v + 1)
	line(2, b.v, b.self() == &b)
	a := [3]int{1, 2, 3}
	line(3, arr(&a) == &a, a)
	o := &node{n: 4}
	line(4, reassign(p, o))
	line(5, selfAssign(p), v.n)
	line(6, held(p))
	line(7, p.later()() == p)
	line(8, raw(p))
	v.next = o
	line(9, walk(p))
	c, q, r := keyed(p, o)
	line(10, c, q == o, r == p)
	*field(p) += 10
	*elem(&a) += 10
	line(11, v.n, a)
	n, cp := copyOf(p)
	line(12, n, cp.n, v.n)
	deferred(p)
	spawned(p)
	line(13, v.n)
	line(14, notNil(p), two(&p) == p, *twoOuter(&p) == p)
	line(15, each(p, o, p), v.n, o.n)
	i := 1
	line(16, both(&i), i)
	line(17, viaField(struct{ p *node }{p}) == p)
	rr, ok := result(p)
	line(18, rr == p, ok)
	var z *node
	try(19, func() { _ = z.self() })
	try(20, func() { _ = held(z) })
	try(21, func() { _ = notNil(z) })
	try(22, func() { _, _ = result(z) })
	try(23, func() { _ = raw(z) })
	try(24, func() { _ = viaField(struct{ p *node }{}) })
	try(25, func() { var zb *Box[int]; _ = zb.self() })
	try(26, func() { _ = selfAssign(z) })
	try(27, func() { var za *[3]int; _ = arr(za) })
	try(28, func() { _ = z.later() })
	try(29, func() { _ = z.later()() })
	try(30, func() { var zp **node; _ = twoOuter(zp) })
}
