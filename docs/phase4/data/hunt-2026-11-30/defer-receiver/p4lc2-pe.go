package main

import "fmt"

type conn struct{ n int }

func (c *conn) shut0() { fmt.Println("pointer method", c.n) }

func (c conn) val0() { fmt.Println("value method", c.n) }

func (c conn) val3(a1, a2, a3 int) { fmt.Println("value three", c.n, a1+a3) }

type holder struct {
	cs [2]conn
	c  conn
	p  *conn
}

func slices() {
	v := []conn{{7}}
	defer v[0].shut0()
	defer v[0].val3(1, 2, 3)
	defer v[0].val0()
	func() { v = []conn{{9}} }()
}

func structs() {
	h := holder{c: conn{2}, p: &conn{12}}
	h.cs[1].n = 3
	defer h.cs[1].shut0()
	defer h.cs[1].val3(1, 2, 3)
	defer h.c.val0()
	defer h.p.shut0()
	func() { h = holder{c: conn{5}, p: &conn{15}}; h.cs[1].n = 4 }()
}

func maps() {
	m := map[string]*conn{"a": {5}}
	mv := map[string]conn{"a": {6}}
	defer m["a"].shut0()
	defer mv["a"].val0()
	func() { m = map[string]*conn{"a": {50}}; mv = map[string]conn{"a": {60}} }()
}

func pointers() {
	p := &conn{8}
	defer p.shut0()
	defer p.val0()
	func() { p = &conn{80} }()
}

func spawned() {
	done := make(chan bool)
	q := []conn{{10}}
	w := func(c conn) { c.val0(); done <- true }
	go w(q[0])
	<-done
	func() { q = []conn{{100}}; w = nil }()
}

func main() {
	slices()
	structs()
	maps()
	pointers()
	spawned()
}
