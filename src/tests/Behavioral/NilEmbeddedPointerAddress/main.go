package main

import (
	"fmt"
	"sync/atomic"
)

type counter struct{ v int }

func (c *counter) bump()   { c.v++ }
func (c counter) get() int { return c.v }

type conn struct {
	n    int
	hits atomic.Int64
	c    counter
	arr  [3]int
	in   struct{ x, y int }
}

func (c *conn) add()    { c.n++ }
func (c conn) val() int { return c.n }

type session struct{ *conn }
type handler struct {
	session
	k int
}
type deep struct{ *handler }
type box struct{ h handler }

var gh handler

func try(name string, f func()) {
	defer func() { fmt.Println(name, "recovered:", recover()) }()
	f()
	fmt.Println(name, "went on")
}

func ptrTo(h *handler) *int { return &h.n }
func ptrToV(h handler) *int { return &h.n }
func (h *handler) p() *int  { return &h.n }
func (h handler) pv() *int  { return &h.n }
func use(p *int)            { fmt.Println("use called", p != nil) }

type gen[T any] struct {
	*conn
	t T
}

func gptr[T any](g *gen[T]) *int { return &g.n }

func main() {
	var h handler
	try("addr", func() { p := &h.n; _ = p })
	try("arr", func() { p := &h.arr; _ = p })
	try("elem", func() { p := &h.arr[1]; _ = p })
	try("slice", func() { p := h.arr[:]; _ = p })
	try("nested", func() { p := &h.in.x; _ = p })
	try("struct", func() { p := &h.c; _ = p })
	try("methodvalue", func() { f := h.hits.Add; _ = f })
	try("methodvalue2", func() { f := h.c.bump; _ = f })
	try("methodvalue3", func() { f := h.c.get; _ = f })
	try("promoted ptr method", func() { f := h.add; fmt.Println(f != nil) })
	try("promoted val method", func() { f := h.val; fmt.Println(f != nil) })
	try("arg", func() { use(&h.n) })
	try("func", func() { use(ptrTo(&h)) })
	try("funcv", func() { use(ptrToV(h)) })
	try("method", func() { use(h.p()) })
	try("methodv", func() { use(h.pv()) })
	try("global", func() { p := &gh.n; _ = p })
	ph := &handler{}
	try("pointer", func() { p := &ph.n; _ = p })
	try("pointer mv", func() { f := ph.hits.Add; _ = f })
	var d deep
	try("deep", func() { p := &d.n; _ = p })
	try("deep k", func() { p := &d.k; _ = p })
	d.handler = ph
	try("deep2", func() { p := &d.n; _ = p })
	try("deep2 k", func() { p := &d.k; _ = p })
	bs := []box{{}}
	try("sliceel", func() { p := &bs[0].h.n; _ = p })
	m := map[string]*handler{"a": ph}
	try("map", func() { p := &m["a"].n; _ = p })
	var g gen[string]
	try("generic", func() { use(gptr(&g)) })
	try("generic2", func() { p := &g.n; _ = p })
	try("lit", func() { p := &struct{ p *int }{&h.n}; _ = p })
	try("defer", func() { defer use(&h.n); fmt.Println("not reached") })
	try("defer2", func() { defer h.hits.Add(1); fmt.Println("not reached") })
	try("go", func() { ch := make(chan *int, 1); ch <- &h.n })

	// the address stays with the conn it was taken from
	a, b := &conn{n: 1}, &conn{n: 2}
	h.conn = a
	p := &h.n
	f := h.hits.Add
	bump := h.c.bump
	arr := &h.arr
	el := &h.arr[1]
	x := &h.in.x
	h.conn = b
	*p = 10
	f(5)
	bump()
	arr[0] = 7
	*el = 8
	*x = 9
	fmt.Println(a.n, a.hits.Load(), a.c.v, a.arr, a.in, b.n, b.hits.Load(), b.c.v, b.arr, b.in)
	fmt.Println(p == &a.n, p == &h.n, p == &b.n)
	gh.conn = a
	gp := &gh.n
	gh.conn = b
	*gp = 11
	ph.conn = a
	pp := &ph.n
	pf := ph.hits.Add
	ph.conn = b
	*pp += 5
	pf(1)
	fmt.Println(a.n, a.hits.Load(), b.n, b.hits.Load())
	d.handler = ph
	dp := &d.n
	dk := &d.k
	d.handler = &handler{session{a}, 3}
	*dp = 20
	*dk = 30
	fmt.Println(a.n, b.n, ph.k, d.k)
	bs[0].h.conn = a
	bp := &bs[0].h.n
	bs[0].h.conn = b
	*bp = 40
	fmt.Println(a.n, b.n)
	g.conn = a
	g1 := gptr(&g)
	g2 := &g.n
	g.conn = b
	*g1 = 50
	*g2++
	fmt.Println(a.n, b.n)
	h.conn = a
	add, val := h.add, h.val
	h.conn = b
	add()
	fmt.Println(a.n, b.n, val())
	h.conn = a
	func() {
		defer h.hits.Add(100)
		defer h.add()
		h.conn = b
	}()
	fmt.Println(a.n, a.hits.Load(), b.n, b.hits.Load())
	h.conn = a
	h.hits.Add(1)
	h.c.bump()
	h.arr[2]++
	(h.conn).in.y = 4
	{
		p := &(h.in).y
		h.conn = b
		*p = 44
	}
	fmt.Println(a.hits.Load(), a.c, a.arr, a.in, b.in)
	type local struct{ *handler }
	l := local{&h}
	lp := &l.n
	h.conn = a
	*lp = 70
	fmt.Println(a.n, b.n)
	var hs [2]handler
	i := 1
	hs[i].conn = a
	hp := &hs[i].n
	hs[i].conn = b
	*hp = 80
	fmt.Println(a.n, b.n)
	mk := func() handler { return h }
	mp := &mk().conn.n
	h.conn = b
	*mp = 90
	fmt.Println(a.n, b.n)
	inc := func(h *handler) *int { return &h.n }
	h.conn = a
	i1 := inc(&h)
	h.conn = b
	*i1 = 60
	fmt.Println(a.n, b.n)
}
