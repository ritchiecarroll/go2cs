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
}
