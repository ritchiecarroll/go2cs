// Package positions: a method value in every place an expression can stand.
package positions

import (
	"fmt"
	"slices"

	"BoundPastHiddenEmbed/positions/lib"
)

type h struct{ *lib.In }
type fn = func() int
type rec struct {
	f fn
	g []fn
}

func ret(p h) fn            { return p.Read }
func ret2(p h) (fn, func()) { return p.Read, p.Inc }
func named(p h) (f fn, e error) {
	f = p.Read
	return
}
func two(f, g fn) fn { return func() int { return f()*100 + g() } }
func id(f fn) fn     { return f }

var all []fn

func add(fs ...fn) { all = append(all, fs...) }

func show(p h, name string, fs ...fn) {
	p.Swap(999)
	for _, f := range fs {
		fmt.Print(name, " ", f(), " ")
	}
	fmt.Println()
}

func mk(n int) h { return h{lib.NewIn(n)} }

var n0 = 0

// Run runs it.
func Run() {
	p := mk(1)
	show(p, "ret", ret(p))
	p = mk(2)
	a, inc := ret2(p)
	inc()
	b, _ := named(p)
	show(p, "ret2", a, b)
	p = mk(3)
	r := rec{p.Read, []fn{p.Read, id(p.Read)}}
	show(p, "lit", r.f, r.g[0], r.g[1])
	p = mk(4)
	m := map[string]fn{"a": p.Read}
	m["b"] = p.Read
	show(p, "map", m["a"], m["b"])
	p = mk(5)
	if f := p.Read; f() == 5 {
		show(p, "if", f)
	} else if g := p.Read; g() == 6 {
		fmt.Println("no")
	}
	p = mk(6)
	if p.N == 0 {
	} else if f := p.Read; true {
		show(p, "elseif", f)
	}
	p = mk(7)
	for f := p.Read; n0 < 1; n0++ {
		show(p, "for", f)
	}
	p = mk(8)
	n := 0
	for f := fn(nil); n < 3; f = p.Read {
		if f != nil {
			p.Inc()
			fmt.Print("post ", f(), " ")
		}
		n++
	}
	fmt.Println()
	p = mk(9)
	for two(p.Read, p.Read)() < 1111 {
		p.Inc()
	}
	fmt.Println("cond", p.Read())
	p = mk(10)
	switch f := p.Read; id(p.Read)() {
	case id(p.Read)():
		show(p, "switch", f)
	}
	p = mk(11)
	c := make(chan fn, 2)
	c <- p.Read
	select {
	case c <- p.Read:
	default:
	}
	show(p, "chan", <-c, <-c)
	p = mk(12)
	fs := slices.Collect(func(y func(fn) bool) { _ = y(p.Read) && y(p.Read) })
	show(p, "iter", fs...)
	p = mk(13)
	cl := func() fn { return p.Read }
	x := cl()
	show(p, "closure", x)
	p = mk(14)
	add(p.Read, id(id(p.Read)))
	show(p, "variadic", all...)
	p = mk(15)
	func() {
		defer func(f fn) { show(p, "defer", f) }(p.Read)
		p.Inc()
	}()
	p = mk(16)
	q := two(p.Read, func() int { return p.Read() })
	p.Swap(17)
	fmt.Println("mixed", q())
	p = mk(18)
	ok := p.N > 0 && show2(p.Read) || show2(p.Read)
	fmt.Println(ok)
	p = mk(19)
	var arr [2]fn
	arr[1], arr[0] = p.Read, p.Read
	show(p, "arr", arr[:]...)
	ps := []h{mk(20), mk(21)}
	for i := range ps {
		arr[i] = ps[i].Read
		defer ps[i].Inc()
	}
	ps[0].Swap(0)
	ps[1] = mk(0)
	fmt.Println(arr[0](), arr[1]())
	var e any = p.Read
	p.Swap(1)
	fmt.Println(e.(fn)())
	g := h.Read
	fmt.Println(g(p), (*lib.In).Read(p.In))
L:
	for i := 0; ; i++ {
		f := p.Read
		switch {
		case i == 1:
			p.Inc()
			fmt.Println("label", f())
			break L
		}
	}
}

func show2(f fn) bool { fmt.Print("and ", f(), " "); return false }
