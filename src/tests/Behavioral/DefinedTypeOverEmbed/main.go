package main

import (
	"fmt"

	"DefinedTypeOverEmbed/doelib"
)

// A defined type over a struct that EMBEDS (`type D S`, S embedding T by value and *U by pointer) has S's
// promoted fields and methods: d.n, d.hits, d.set(), d.bump(). Every arm is read through a value receiver,
// a pointer receiver, an addressable local and a pointer, and once more with S in another package.

type T struct{ n int }

func (t *T) set(v int) { t.n = v }

func (t T) get() int { return t.n }

type U struct{ hits int }

func (u *U) bump() { u.hits++ }

type S struct {
	T
	*U
	own int
}

type D S

func (d D) show() string { return fmt.Sprint("show ", d.n, d.get(), d.hits, d.own) }

func (d *D) poke() {
	d.set(7)
	d.n++
	d.bump()
	d.hits += 10
	d.own = 2
}

// X is the cross-package arm: its underlying struct, and both embeds, live in doelib.
type X doelib.Outer

func (x X) show() string { return fmt.Sprint("xshow ", x.N, x.Get(), x.Hits, x.Own) }

func (x *X) poke() {
	x.Set(4)
	x.N++
	x.Bump()
	x.Hits += 20
	x.Own = 3
}

func main() {
	d := D{U: &U{}}
	d.set(3)
	fmt.Println(d.get())
	fmt.Println(d.n)
	d.bump()
	fmt.Println(d.hits)
	d.hits = 5
	d.n = 9
	fmt.Println(d.show())
	d.poke()
	fmt.Println(d.show())
	p := &d
	p.set(11)
	p.bump()
	fmt.Println(p.n, p.hits, p.get())
	pn, ph := &d.n, &d.hits
	*pn, *ph = 40, 50
	fmt.Println(d.n, d.hits)

	x := X{Counter: &doelib.Counter{}}
	x.Set(6)
	fmt.Println(x.Get(), x.N)
	x.Bump()
	x.Hits = 8
	fmt.Println(x.show())
	x.poke()
	fmt.Println(x.show())
	q := &x
	q.Set(12)
	q.Bump()
	fmt.Println(q.N, q.Hits, q.Get())
	qn, qh := &x.N, &x.Hits
	*qn, *qh = 60, 70
	fmt.Println(x.N, x.Hits)
}
