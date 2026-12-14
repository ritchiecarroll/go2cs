// PromotedImplFieldShadow: a struct embeds a foreign interface whose only method, `span()`, is unexported, and ALSO
// declares its own FIELD named `span` -- go.opentelemetry.io/otel/trace's autoSpan, whose `span *telemetry.Span` sits
// beside the embedded embedded.Span. In Go the depth-0 field shadows the promoted method; the converted struct must
// still implement the embedded interface without declaring a second member named `span` (CS0102). Both receiver
// forms are reached through the interface, and a CONTROL type with no such member keeps the ordinary promoted
// implementation.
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

var _ Span = &autoSpan{}
var _ Span = valueSpan{}
var _ Span = controlSpan{}
var _ Finisher = valueSpan{}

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
}
