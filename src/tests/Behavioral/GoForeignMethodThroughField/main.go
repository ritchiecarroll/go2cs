// A go statement calls a pointer method of another package's struct that is a field, an embedded struct, an array
// element or a package variable's field. The box of such a place comes from go2cs-gen itself, so the record of the
// goroutine says whether the method returns a value: a method of this package can have the same name.

package main

import (
	"fmt"

	"GoForeignMethodThroughField/pumplib"
)

type station struct{ p pumplib.Pump }

type line struct{ pumplib.Pump }

type deep struct {
	o pumplib.Outer
	a [3]pumplib.Pump
	i struct{ p pumplib.Pump }
	b pumplib.Box[string]
}

var global station

func (s *station) run() { go s.p.Stop() }

// The same names, and the other kind of result.
type own struct{ n int }

func (o *own) Stop() bool       { o.n++; return true }
func (o *own) StopN(n int) bool { o.n += n; return true }
func (o *own) HaltN(n int)      { o.n -= n }

func main() {
	c := make(chan int)
	show := func(what string) { fmt.Println(what, <-c) }
	pump := func(n int) pumplib.Pump { return pumplib.Pump{N: n, Done: c} }

	s := &station{pump(0)}
	s.run()
	show("receiver")
	go s.p.Stop()
	show("field")
	go s.p.StopN(5)
	show("argument")
	go s.p.Halt()
	show("result")
	go s.p.HaltN(2)
	show("argument and result")
	go (*pumplib.Pump).Stop(&s.p)
	show("method expression")
	p := &s.p
	go p.StopN(3)
	show("pointer to the field")

	l := line{pump(10)}
	go l.Stop()
	show("embedded")
	go l.Pump.StopN(7)
	show("embedded by name")

	d := &deep{o: pumplib.Outer{In: pump(20)}, b: pumplib.Box[string]{Done: make(chan string)}}
	d.a[1], d.i.p, global.p = pump(30), pump(40), pump(50)
	go d.o.In.Stop()
	show("field of a field")
	go d.a[1].StopN(2)
	show("array element")
	go d.i.p.Stop()
	show("unnamed struct")
	go global.p.Stop()
	show("package variable")
	go d.b.Put("v")
	fmt.Println("generic", <-d.b.Done)

	fmt.Println(s.p.N, l.N, d.o.In.N, d.a[1].N, d.i.p.N, global.p.N, d.b.V)

	o := &own{}
	fmt.Println(o.Stop(), o.StopN(2), o.n)
	o.HaltN(1)
	fmt.Println(o.n)
}
