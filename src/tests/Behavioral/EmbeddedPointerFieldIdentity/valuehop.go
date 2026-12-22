package main

import (
	"fmt"
	"sync/atomic"
)

type conn struct {
	n       int
	counter atomic.Int32
	addr    struct{ port int }
}

func (c *conn) bump() { c.n++ }

type session struct{ *conn }

// handler reaches conn's fields through a VALUE embed that itself embeds a pointer, so &h.n is the address of a field
// of *h.conn: replacing the embedded pointer does not move it.
type handler struct{ session }

// deep puts two value embeds above the pointer.
type deep struct{ handler }

// alt is a defined type over the struct holding the pointer.
type alt session
type altHandler struct{ alt }

// box puts a generic value embed above the pointer.
type box[T any] struct {
	*conn
	v T
}
type boxHandler struct{ box[string] }

// link puts a second pointer below the first: the address belongs to the innermost pointee.
type link struct{ *session }
type linkHandler struct{ link }

var global = handler{session{&conn{n: 1}}}

func count(h *handler) *int { return &h.n }

func report(name string, p *int, old, now *conn) {
	*p = 10
	fmt.Println(name, p == &old.n, old.n, now.n)
}

func valueHops() {
	old := &conn{n: 1}
	h := &handler{session{old}}
	p := count(h)
	h.conn = &conn{n: 2}
	report("pointer", p, old, h.conn)

	old = global.conn
	p = &global.n
	global.conn = &conn{n: 2}
	report("global", p, old, global.conn)

	old = &conn{n: 1}
	l := handler{session{old}}
	p = &l.n
	l.conn = &conn{n: 2}
	report("local", p, old, l.conn)

	old = &conn{n: 1}
	s := []handler{{}, {session{old}}}
	p = &s[1].n
	s[1].conn = &conn{n: 2}
	report("slice", p, old, s[1].conn)

	old = &conn{n: 1}
	m := map[string]*handler{"a": {session{old}}}
	p = &m["a"].n
	m["a"].conn = &conn{n: 2}
	report("map", p, old, m["a"].conn)

	old = &conn{n: 1}
	d := &deep{handler{session{old}}}
	p = &d.n
	d.conn = &conn{n: 2}
	report("deep", p, old, d.conn)

	old = &conn{n: 1}
	a := &altHandler{alt{old}}
	p = &a.n
	a.conn = &conn{n: 2}
	report("defined", p, old, a.conn)

	old = &conn{n: 1}
	b := &boxHandler{box[string]{old, "v"}}
	p = &b.n
	b.conn = &conn{n: 2}
	report("generic", p, old, b.conn)

	old = &conn{n: 1}
	k := &linkHandler{link{&session{old}}}
	p = &k.n
	k.conn = &conn{n: 2}
	report("link", p, old, k.conn)

	old = &conn{}
	h.conn = old
	c := &h.counter
	add := h.counter.Add
	bump := h.bump
	port := &h.addr.port
	func() {
		defer h.counter.Add(100)
		h.conn = &conn{}
	}()
	c.Add(1)
	add(10)
	bump()
	*port = 80
	fmt.Println("methods", old.counter.Load(), old.n, old.addr.port, h.counter.Load(), h.n, h.addr.port)

	keys := map[*int]string{&old.n: "old"}
	h.conn = old
	fmt.Println("key", keys[&h.n], &h.n == &h.session.n, &h.n == &h.session.conn.n)

	func() {
		defer func() { fmt.Println("nil", recover()) }()
		h.conn = nil
		q := &h.n
		fmt.Println("unreached", q)
	}()
}
