package main

import "fmt"

type node struct {
	v    int
	next *node
}

func advance(pp **node) { *pp = (*pp).next }

func (n *node) touch() {
	q := &n
	_ = q
	n.v++
}

func (n *node) outer() { n.touch(); n.v += 10 }

func (n *node) walk() int {
	p := &n
	*p = (*p).next
	return n.v
}

func (n *node) safe() bool {
	q := &n
	return *q == nil
}

func (n *node) later() func() {
	return func() {
		q := &n
		(*q).v += 100
	}
}

func (n node) get() int { return n.v }

type toucher interface{ touch() }

type wrap struct {
	node
	tag int
}

type holder struct {
	n  node
	p  *node
	ns [2]node
}

type Box[T any] struct{ v T }

func (b *Box[T]) grab(v T) {
	q := &b
	(*q).v = v
}

type Count int

func (c *Count) bump() {
	p := &c
	**p += 1
}

type Fn func() int

func (f *Fn) Wrap(add int) {
	old := *f
	*f = func() int { return old() + add }
}

func mk() *Fn {
	var f Fn = func() int { return 1 }
	return &f
}

func values() string {
	x := node{v: 1}
	x.touch()
	f := x.touch
	f()
	e := (*node).touch
	e(&x)
	var t toucher = &x
	t.touch()
	x.outer()
	y := node{v: 20, next: &node{v: 30}}
	w := y.walk()
	var z *node
	return fmt.Sprint(x.v, y.v, w, z.safe(), x.safe())
}

func paths() string {
	s := []node{{v: 1}, {v: 2}}
	s[0].touch()
	ps := []*node{{v: 3}}
	ps[0].touch()
	m := map[string]*node{"k": {v: 4}}
	m["k"].touch()
	h := holder{p: &node{v: 5}}
	h.n.touch()
	h.p.touch()
	h.ns[1].touch()
	ph := &h
	ph.n.touch()
	ph.ns[0].touch()
	w := wrap{node: node{v: 6}}
	w.touch()
	pw := &w
	pw.touch()
	pw.node.touch()
	var a [2]node
	a[1].touch()
	for i := range s {
		s[i].touch()
	}
	return fmt.Sprint(s, ps[0].v, m["k"].v, h.n.v, h.p.v, h.ns, w.v, a)
}

func deferred() (r string) {
	x := node{v: 1}
	p := &node{v: 2}
	done := make(chan bool)
	defer func() { r = fmt.Sprint(x.v, p.v) }()
	defer x.touch()
	defer p.touch()
	go func() { x.touch(); done <- true }()
	<-done
	l := x.later()
	l()
	return
}

func others() string {
	b := Box[int]{}
	b.grab(7)
	pb := &Box[string]{}
	pb.grab("s")
	var c Count
	c.bump()
	pc := &c
	pc.bump()
	(*pc).bump()
	return fmt.Sprint(b.v, pb.v, c)
}

func derefs() string {
	p := mk()
	(*p).Wrap(1)
	g := (*p).Wrap
	g(2)
	pp := &p
	(*(*pp)).Wrap(4)
	(**pp).Wrap(8)
	fs := []*Fn{mk()}
	(*fs[0]).Wrap(16)
	(*mk()).Wrap(32)
	func() {
		defer (*p).Wrap(64)
	}()
	n := &node{v: 1}
	(*n).touch()
	(*n).outer()
	k := (*n).get()
	var nilp *Fn
	caught := func() (c bool) {
		defer func() { c = recover() != nil }()
		(*nilp).Wrap(1)
		return
	}()
	return fmt.Sprint((*p)(), (*fs[0])(), n.v, k, caught)
}

func main() {
	fmt.Println(values())
	fmt.Println(paths())
	fmt.Println(deferred())
	fmt.Println(others())
	fmt.Println(derefs())
}
