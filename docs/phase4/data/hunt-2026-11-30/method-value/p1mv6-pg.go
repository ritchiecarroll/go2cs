package main

import "fmt"

type C struct{ n int }

func (c C) Get() int   { return c.n }
func (c *C) Inc() int  { c.n++; return c.n }
func (c *C) PGet() int { return c.n }

type VI struct{ *C }
type H struct{ p *C }
type G interface{ Get() int }

func use1(f func() int) int               { return f() }
func use3(a int, f func() int, b int) int { return a*10000 + f()*100 + b }
func ok() bool                            { return true }
func no() bool                            { return false }
func say(s string) int                    { fmt.Println("  call", s); return 0 }

var stored func() int

func store(f func() int) int { stored = f; return 0 }

var pc C
var pv = use3(0, pc.Get, pc.Inc())
var pe = &C{}
var pw = use3(0, pe.Get, pe.Inc())

func cond(c C) bool { return use3(0, c.Get, c.Inc()) == 101 }

func main() {
	fmt.Println("package var", pv, pw)

	var a C
	if no() || use3(0, a.Get, a.Inc()) == 101 {
		fmt.Println("or-operand: 101")
	} else {
		fmt.Println("or-operand: other")
	}

	var b C
	if !(use3(say("b1"), b.Get, b.Inc()) == 101) {
		fmt.Println("negated: other")
	} else {
		fmt.Println("negated: 101")
	}

	var c C
	if use1(c.Get) == 0 && c.Inc() > 0 {
		fmt.Println("left copy, right call: taken", c.n)
	} else {
		fmt.Println("left copy, right call: not taken", c.n)
	}

	var d C
	v := ok() && use3(0, d.Get, d.Inc()) == 101
	fmt.Println("assigned condition", v, cond(C{}))

	vi := VI{&C{}}
	if use3(0, vi.Get, vi.Inc()) == 101 {
		fmt.Println("promoted through pointer: 101")
	} else {
		fmt.Println("promoted through pointer: other")
	}

	h := H{&C{}}
	switch {
	case use3(0, h.p.Get, h.p.Inc()) == 101:
		fmt.Println("field pointer label: 101")
	default:
		fmt.Println("field pointer label: other")
	}

	e := &C{}
	swap := func() int { e = &C{5}; return 0 }
	fmt.Println("pointer reassigned", use3(0, e.Get, swap()))
	for n := 0; use3(0, e.Get, e.Inc()) < 800 && n < 2; n++ {
	}
	fmt.Println("for cond pointer", e.n)

	var i G = C{1}
	reset := func() int { i = C{2}; return 0 }
	if use3(0, i.Get, reset()) == 200 {
		fmt.Println("interface in condition: 200")
	} else {
		fmt.Println("interface in condition: other")
	}

	p := &C{1}
	q := &C{2}
	sw := func() int { p = q; return 0 }
	switch {
	case use3(0, p.PGet, sw()) == 200:
		fmt.Println("pointer method in label: 200")
	default:
		fmt.Println("pointer method in label: other")
	}

	var k C
	switch x := any(use3(0, k.Get, k.Inc())).(type) {
	case int, int8:
		fmt.Println("type switch guard", x)
	}

	var m C
	switch use3(0, m.Get, m.Inc()) {
	case use3(0, m.Get, m.Inc()):
		fmt.Println("tag and label: equal")
	case 101:
		fmt.Println("tag and label: 101")
	}

	var r C
	ch := make(chan int, 1)
	select {
	case ch <- use3(0, r.Get, r.Inc()):
		fmt.Println("select send", <-ch)
	}

	var s C
	for range use3(0, s.Get, s.Inc()) - 100 {
		fmt.Println("range count", s.n)
	}

	var t C
	for j := 0; j < 150; j += use3(0, t.Get, t.Inc()) {
	}
	fmt.Println("for post", t.n)

	var u C
	f := func() bool { return ok() && use3(0, u.Get, u.Inc()) == 101 }
	fmt.Println("closure return", f())

	var w C
	if x := store(w.Get); x == 0 && w.Inc() > 0 {
		fmt.Println("if init then cond", stored(), w.n)
	}

	var y C
	if use3(say("y1"), y.Get, y.Inc()) == 101 && use3(say("y2"), y.Get, y.Inc()) == 202 {
		fmt.Println("two copies in one condition")
	}

	var z *C
	func() {
		defer func() { fmt.Println("nil pointer:", recover() != nil) }()
		fmt.Println(use3(0, z.Get, say("z")))
	}()
}
