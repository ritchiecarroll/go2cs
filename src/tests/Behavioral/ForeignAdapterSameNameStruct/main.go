// A pointer adapter for ANOTHER package's struct, built in a package that declares its OWN struct of
// the same simple name with same-named methods of other parameters.
//
// main converts *impl.SinkImpl to api.Sink, so main records the pair and main's generator writes the
// adapter. That adapter must forward to impl.SinkImpl's methods. It forwarded by extension syntax
// instead (`m_box.Create(n)`), which C# bound to main's own SinkImpl methods: CS1501 "No overload for
// method 'Create' takes 1 arguments". client-go's tools/events is the measured instance: it declares
// EventSinkImpl and passes &typedv1core.EventSinkImpl{} as a record.EventSink.
package main

import (
	"ForeignAdapterSameNameStruct/api"
	"ForeignAdapterSameNameStruct/impl"
)

// SinkImpl has the foreign struct's name and method names, with other signatures.
type SinkImpl struct{ Base int }

var local *SinkImpl

func (e *SinkImpl) Create(tag string, n int) int { return e.Base + n + len(tag) }

func (e *SinkImpl) Update(tag string) string { return tag + "!" }

func (e *SinkImpl) Self(tag string) *SinkImpl { local = e; e.Base += len(tag); return e }

// Box has the foreign generic struct's name, arity and method names, with other signatures.
type Box[T any] struct{ V T }

func (b *Box[T]) Create(tag string, n int) int { return n + len(tag) }

func (b *Box[T]) Update(tag string) string { return tag + "?" }

func (b *Box[T]) Self(tag string) *Box[T] { return b }

// localSink is main's own interface over main's own SinkImpl, the control: its adapter is local.
type localSink interface {
	Create(tag string, n int) int
}

func main() {
	f := &impl.SinkImpl{Base: 40}
	var s api.Sink = f
	c, u, b := api.Use(s)
	println("foreign through api.Use:", c, u, b)
	println("foreign direct:", s.Create(1), s.Update(1), s.Self() == any(f), f.Base)

	var nilSink api.Sink = (*impl.SinkImpl)(nil)
	println("typed nil pointer in the interface:", nilSink != nil)

	g := &impl.Box[int]{V: 7}
	var gs api.Sink = g
	gc, gu, gb := api.Use(gs)
	println("foreign generic through api.Use:", gc, gu, gb, gs.Self() == any(g))

	lb := &Box[string]{V: "v"}
	var lbs localSink = lb
	println("local generic:", lbs.Create("ab", 1), lb.Update("y"), lb.Self("z").V)

	l := &SinkImpl{Base: 1}
	var ls localSink = l
	println("local:", ls.Create("ab", 2), l.Update("x"), l.Self("abc").Base)
}
