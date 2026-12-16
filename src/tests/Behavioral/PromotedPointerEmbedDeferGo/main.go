// A deferred or spawned call of a POINTER-receiver method promoted through an embedded POINTER binds that
// pointer when the statement runs, as a method value does.
package main

import (
	"fmt"

	"PromotedPointerEmbedDeferGo/lib"
)

type point struct{ x, y int }

func (p *point) Move(d int) { p.x += d }

func (p *point) Later(c chan<- int) { c <- p.x * 10 }

func (p *point) Reset() { p.x = 0 }

func (p *point) Get() int { return p.x }

type outer struct{ *point }

type deep struct{ outer }

type mixed struct {
	name string
	*point
}

type counted struct{ *lib.Counter }

// A value embed after the pointer: Move is called on the point inside midv, not on a pointer embed.
type midv struct{ point }

type ptrThenValue struct{ *midv }

// An embedded field named as its own type is renamed in C#; so is the field that reaches it.
type Counter struct{ *lib.Counter }

type wrap2 struct{ *Counter }

// A defined type over outer keeps outer's fields, so a.Move is promoted through a.point.
type alt outer

// Tally is promoted through lib's unexported embed link, which the walk names past.
type chained struct{ *lib.Chain }

func moved(o outer) int {
	defer o.Move(7)
	return o.x
}

func reset(o outer) {
	defer o.Reset()
	o.Move(1)
}

func deepMoved(d deep) {
	defer d.Move(3)
}

func ptrOuter(op *outer) {
	defer op.Move(2)
}

func got(o outer) (n int) {
	defer func() { n += o.Get() }()
	defer o.Move(5)
	return 0
}

// The embedded pointer is read at the defer statement: the later reassignment does not move the deferred call.
func rebound(o outer, other *point) {
	defer o.Move(1000)
	o.point = other
	o.Move(1)
}

func foreign(c counted) {
	defer c.Add(9)
	c.Add(1)
}

func valueAfterPointer(v ptrThenValue) {
	defer v.Move(4)
	v.x = 50
}

func renamed(c Counter) {
	defer c.Add(10)
	c.Counter = &lib.Counter{N: 900}
}

func renamedDeep(w wrap2) {
	defer w.Add(1)
}

// Before the cure this deferred call read a.point when it ran, and moved the new point.
func reboundAlt(a *alt) {
	defer a.Move(7)
	a.point = &point{100, 0}
}

func chain(c chained) {
	defer c.Plus(3)
	c.Swap()
}

func main() {
	o := outer{&point{5, 0}}
	moved(o)
	c := make(chan int)
	go o.Later(c)
	fmt.Println(o.x, <-c)
	reset(o)
	fmt.Println(o.x)
	d := deep{outer{&point{1, 0}}}
	deepMoved(d)
	go d.Later(c)
	fmt.Println(d.x, <-c)
	ptrOuter(&o)
	fmt.Println(o.x, got(o))
	m := mixed{"m", &point{4, 0}}
	func() { defer m.Move(6) }()
	go m.Later(c)
	fmt.Println(m.name, m.x, <-c)
	other := &point{}
	rebound(o, other)
	fmt.Println(o.x, other.x)
	k := counted{&lib.Counter{N: 2}}
	foreign(k)
	go k.Report(c)
	fmt.Println(k.N, <-c)
	v := ptrThenValue{&midv{point{1, 0}}}
	valueAfterPointer(v)
	fmt.Println(v.x)
	rc := Counter{&lib.Counter{N: 1}}
	keepCounter := rc.Counter
	renamed(rc)
	fmt.Println(keepCounter.N, rc.N)
	w := wrap2{&Counter{&lib.Counter{N: 3}}}
	renamedDeep(w)
	fmt.Println(w.N)
	start := &point{5, 0}
	a := &alt{start}
	reboundAlt(a)
	fmt.Println(start.x, a.x)
	ch := chained{lib.NewChain(1)}
	oldTally := ch.Tally
	chain(ch)
	fmt.Println(oldTally.N, ch.N)
}
