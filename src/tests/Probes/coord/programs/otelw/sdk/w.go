package sdk

import (
	"example.com/otelw/embedded"
	"example.com/otelw/noop"
	"example.com/otelw/trace"
)

// Exported wrappers with the names of what they embed, as users write them.
type Span struct {
	noop.Span
	N int
}

func (s Span) Name() string { return "wrapped" }

type Tracer struct{ noop.Tracer }

func (Tracer) Start(name string) trace.Span { return Span{N: len(name)} }

type TracerProvider struct {
	noop.TracerProvider
	T Tracer
}

func (p *TracerProvider) Tracer(name string) trace.Tracer { return p.T }

type PSpan struct{ *noop.Span }

type Outer struct{ Span }

func Wrapped() []bool {
	var tp trace.TracerProvider = &TracerProvider{}
	t := tp.Tracer("x")
	s := t.Start("abc")
	_, a := any(tp).(embedded.TracerProvider)
	_, b := any(t).(embedded.Tracer)
	_, c := any(s).(embedded.Span)
	_, d := any(Span{}).(embedded.Span)
	_, e := any(&Span{}).(embedded.Span)
	_, f := any(PSpan{&noop.Span{}}).(embedded.Span)
	_, g := any(Outer{}).(embedded.Span)
	_, h := any(Outer{}).(trace.Span)
	_, i := any(Tracer{}).(embedded.Span)
	return []bool{a, b, c, d, e, f, g, h, i, s.Name() == "wrapped"}
}
