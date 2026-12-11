package main

import (
	"fmt"

	"DefinedTypeOverEmbed/doelib"
)

// A defined type over a struct that EMBEDS (`type D S`, S embedding T by value and *U by pointer) has S's
// promoted fields and methods: d.n, d.hits, d.set(), d.bump(). Every arm is read through a value receiver,
// a pointer receiver, an addressable local and a pointer, and once more with S in another package.
// T embeds V, so d.z is promoted from depth 2.

type V struct{ z int }

type T struct {
	V
	n int
}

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

// E is a second defined type over S that declares a METHOD named like S's promoted field hits: at depth 0
// the method shadows the field, so e.hits() is E's method and e.n is still S's promoted field.
type E S

func (e E) hits() int { return e.n * 100 }

// S2 is a same-package struct over a FOREIGN embed, and D2 a defined type over it.
type S2 struct {
	doelib.Inner
	k int
}

type D2 S2

// Y is a defined type over the FOREIGN doelib.Outer that declares a method named like Outer's promoted field
// Hits: the method shadows the field on this route too.
type Y doelib.Outer

func (y Y) Hits() int { return y.N * 100 }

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

	d.z = 13
	pz := &d.z
	*pz += 1
	fmt.Println("depth2", d.z, d.T.V.z)

	e := E{U: &U{hits: 4}}
	e.n = 2
	fmt.Println("shadow", e.hits(), e.n, e.U.hits)

	d2 := D2{k: 1}
	d2.N = 5
	d2.Set(d2.N + 1)
	pN := &d2.N
	*pN *= 3
	fmt.Println("foreign", d2.N, d2.Get(), d2.k)

	y := Y{Counter: &doelib.Counter{Hits: 4}}
	y.N = 2
	hitsOf := y.Hits
	fmt.Println("foreign shadow", y.Hits(), hitsOf(), y.Counter.Hits)

	fmt.Println("identity", &d.hits == &d.U.hits)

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
