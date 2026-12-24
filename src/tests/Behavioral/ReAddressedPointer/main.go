// `&*p` is p itself after a nil check: as an argument, a receiver, an operand, a result and a stored or captured value,
// of a parameter, a receiver and a local.
package main

import "fmt"

type item struct{ n int }

func f(p *item) { p.n++ }

func g(p *int) { *p += 10 }

func h(p **item) { (*p).n += 100 }

func param(p *item, q *int) {
	f(&*p)
	g(&*q)
	h(&p)
	x := &*p
	x.n++
	var y *item = &(*p)
	f(y)
}

func (p *item) self() *item { return &*p }

func plain() {
	v, i := item{}, 1
	p, q := &v, &i
	f(&*p)
	g(&*q)
	param(p, q)
	f(p.self())
	fmt.Println(v.n, i, &*p == p)
}

type node struct {
	n    int
	next *node
}

func inc(p *node)                  { p.n++ }
func (p *node) Inc()               { p.n++ }
func (p *node) again() bool        { return &*p == p }
func (p *node) pass()              { inc(&*p); (&*p).Inc(); inc(&*p.next) }
func (p *node) both(f func(*node)) { f(&(*p)) }
func (p *node) link()              { p.next.next = &*p }

func forward(p *node)           { inc(&*p) }
func paren(p *node)             { inc((&(*(p)))) }
func method(p *node)            { (&*p).Inc() }
func field(p *node) int         { return (&*p).n }
func compare(p, q *node) bool   { return &*p == &*q }
func store(p *node) []*node     { return []*node{&*p} }
func capture(p *node) func()    { return func() { inc(&*p) } }
func gen[T any](p *T, v T) *T   { *(&*p) = v; return &*p }
func deferred(p *node)          { defer inc(&*p); p.n *= 2 }
func arr(p *[3]int) int         { q := &*p; q[1] = 7; return len(&*p) }
func double(pp **node)          { inc(&**pp); inc(&*(*pp)) }
func named(p *node) (r *node)   { r = &*p; return }
func spawn(p *node, c chan int) { go func(q *node) { inc(q); c <- q.n }(&*p); <-c }

func try(name string, f func()) {
	defer func() { fmt.Println(name, recover() != nil) }()
	f()
}

func main() {
	plain()
	a := &node{n: 1, next: &node{n: 10}}
	forward(a)
	paren(a)
	method(a)
	a.pass()
	a.both(inc)
	fmt.Println(a.n, a.next.n, field(a), a.again(), compare(a, a), compare(a, a.next))
	store(a)[0].n++
	capture(a)()
	deferred(a)
	double(&a)
	named(a).n++
	spawn(a, make(chan int, 1))
	a.link()
	fmt.Println(a.n, a.next.next == a)
	x := 1
	*gen(&x, 5) += 2
	v := [3]int{}
	fmt.Println(x, arr(&v), v)
	var z *node
	try("local", func() { inc(&*z) })
	try("param", func() { forward(z) })
	try("return", func() { named(z) })
	try("receiver", func() { z.both(func(*node) {}) })
}
