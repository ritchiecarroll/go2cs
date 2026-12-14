// PromotedImplFieldShadow: a struct embeds a foreign interface whose only method, `span()`, is unexported, and ALSO
// declares its own FIELD named `span` -- go.opentelemetry.io/otel/trace's autoSpan, whose `span *telemetry.Span` sits
// beside the embedded embedded.Span. In Go these are different names, since an unexported name is qualified by its
// package; in C# they share one member namespace. The converted struct must still implement the embedded interface
// without declaring a second member named `span` (CS0102). Both receiver forms are reached through the interface, and
// a CONTROL type with no such member keeps the ordinary promoted implementation. The same holds for a `span` field
// PROMOTED from a struct embed (depth 1, depth 2, through a pointer embed, and through mutual pointer embeds),
// whose accessor TypeGenerator declares on the struct.
package main

import (
	"fmt"

	"PromotedImplFieldShadow/emb"
)

type Span interface {
	emb.Span
	End()
	Name() string
}

// Finisher's record sorts BEFORE the promoted record (a bare local name ahead of the qualified emb one), so its
// partial is generated first and must not forward the shadowed member to the struct's own field.
type Finisher interface {
	emb.Span
	End()
}

// autoSpan: pointer-receiver methods, a shadowing field, reached as *autoSpan.
type autoSpan struct {
	emb.Span

	name  string
	span  *int
	ended bool
}

func (s *autoSpan) End()         { s.ended = true; *s.span++ }
func (s *autoSpan) Name() string { return s.name }

// valueSpan: value-receiver methods, a shadowing field, reached as a value.
type valueSpan struct {
	emb.Span

	name string
	span int
}

func (s valueSpan) End()         {}
func (s valueSpan) Name() string { return fmt.Sprint(s.name, ":", s.span) }

// controlSpan: the same embed with NO member named span -- the ordinary promoted implementation.
type controlSpan struct {
	emb.Span

	name string
}

func (s controlSpan) End()         {}
func (s controlSpan) Name() string { return s.name }

// promotedSpan: no own field named span, but the embedded struct inner carries one, so the struct promotes it.
type inner struct{ span int }

type promotedSpan struct {
	emb.Span
	inner

	name string
}

func (s promotedSpan) End()         {}
func (s promotedSpan) Name() string { return fmt.Sprint(s.name, ":", s.span) }

// deepSpan: the same field promoted from depth 2, through outer.
type outer struct{ inner }

type deepSpan struct {
	emb.Span
	outer

	name string
}

func (s *deepSpan) End()         { s.span++ }
func (s *deepSpan) Name() string { return fmt.Sprint(s.name, ":", s.span) }

// ptrSpan: the same field promoted through a POINTER embed, whose accessor TypeGenerator also declares.
type ptrSpan struct {
	emb.Span
	*inner

	name string
}

func (s ptrSpan) End()         { s.span++ }
func (s ptrSpan) Name() string { return fmt.Sprint(s.name, ":", s.span) }

// ringSpan: the field reached through MUTUAL pointer embeds (ringA embeds *ringB, ringB embeds *ringA), so the
// generator's embed walk must terminate on a cycle: span is promoted from depth 2, tag from depth 1.
type ringA struct {
	*ringB
	span int
}

type ringB struct {
	*ringA
	tag int
}

type ringSpan struct {
	emb.Span
	*ringB

	name string
}

func (s ringSpan) End()         {}
func (s ringSpan) Name() string { return fmt.Sprint(s.name, ":", s.span, s.tag) }

var _ Span = &autoSpan{}
var _ Span = valueSpan{}
var _ Span = controlSpan{}
var _ Finisher = valueSpan{}
var _ Span = promotedSpan{}
var _ Span = &deepSpan{}
var _ Span = ptrSpan{}
var _ Span = ringSpan{}

func main() {
	count := 0
	p := &autoSpan{name: "auto", span: &count}

	var s Span = p
	s.End()
	s.End()
	fmt.Println(s.Name(), p.ended, count, *p.span, s.(*autoSpan) == p)

	v := valueSpan{name: "value", span: 3}
	var sv Span = v
	v.span = 9
	sv.End()
	fmt.Println(sv.Name(), v.Name())

	var sc Span = controlSpan{name: "control"}
	sc.End()
	fmt.Println(sc.Name())

	var f Finisher = valueSpan{name: "finisher", span: 5}
	f.End()
	fmt.Println(f.(Span).Name())

	var e emb.Span = sv
	_, isValue := e.(valueSpan)
	fmt.Println(isValue, s.(emb.Span) != nil)

	var sp Span = promotedSpan{inner: inner{span: 4}, name: "promoted"}
	sp.End()
	fmt.Println(sp.Name())

	d := &deepSpan{outer: outer{inner{span: 6}}, name: "deep"}
	var sd Span = d
	sd.End()
	fmt.Println(sd.Name(), d.span)

	in := &inner{span: 8}
	var spp Span = ptrSpan{inner: in, name: "pointer"}
	spp.End()
	fmt.Println(spp.Name(), in.span)

	b := &ringB{tag: 2}
	b.ringA = &ringA{ringB: b, span: 5}
	var r Span = ringSpan{ringB: b, name: "ring"}
	r.End()
	fmt.Println(r.Name())
}
