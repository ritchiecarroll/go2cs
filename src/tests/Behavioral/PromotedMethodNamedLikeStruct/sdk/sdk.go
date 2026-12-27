// Package sdk mirrors go.opentelemetry.io/auto/sdk: unexported structs named like the method they promote from the
// embedded interfaces, through the noop structs.
package sdk

import (
	"fmt"

	"PromotedMethodNamedLikeStruct/embedded"
	"PromotedMethodNamedLikeStruct/noop"
	"PromotedMethodNamedLikeStruct/trace"
)

type span struct {
	noop.Span
	name string
}

func (s *span) Name() string { return s.name }

type tracer struct {
	noop.Tracer
	scope string
}

func (t *tracer) Start(name string) trace.Span { return &span{name: t.scope + "/" + name} }

// The depth-2 arm: tracerProvider() is promoted through an own struct, then the noop struct.
type providerCore struct{ noop.TracerProvider }

type tracerProvider struct {
	providerCore
	prefix string
}

func (p *tracerProvider) Tracer(name string) trace.Tracer { return &tracer{scope: p.prefix + name} }

func NewTracerProvider(prefix string) trace.TracerProvider { return &tracerProvider{prefix: prefix} }

// Checks asserts this package's own types to the interfaces that they promote through the noop structs. No conversion in
// the program names these pairs.
func Checks() []bool {
	_, a := any(span{}).(embedded.Span)
	_, b := any(&span{}).(embedded.Span)
	_, c := any(tracer{}).(embedded.Tracer)
	_, d := any(tracerProvider{}).(embedded.TracerProvider)
	_, e := any(&tracerProvider{}).(embedded.TracerProvider)
	_, f := any(providerCore{}).(embedded.TracerProvider)
	_, g := any(providerCore{}).(embedded.Tracer)
	return []bool{a, b, c, d, e, f, g}
}

// The embedded interface behind a shallower field of its name: Go promotes its method all the same, by the method's name.
type (
	namedField struct {
		noop.TracerProvider
	}
	byOrdinary struct {
		namedField
		TracerProvider int
	}
	byPointer struct {
		*providerCore
		n int
	}
	// Named like the field, which its accessor for the noop struct cannot be.
	TracerProvider struct {
		providerCore
		n int
	}
	reader interface{ Read() string }
	source struct{ text string }
	inner  struct{ reader }
	reads  struct{ inner }
	mixed  struct {
		reads
		reader int
	}
)

func (s source) Read() string { return "read " + s.text }

// Hidden calls the methods of such embeds through an interface, by value and by pointer.
func Hidden() []string {
	m := mixed{reads{inner{source{"a"}}}, 1}
	var byValue, byAddress interface{ Read() string } = m, &m
	m.inner.reader = source{"b"}
	out := []string{byValue.Read(), byAddress.Read(), m.Read()}

	for _, v := range []any{byOrdinary{}, &byOrdinary{}, byPointer{providerCore: &providerCore{}}, &byPointer{providerCore: &providerCore{}}, TracerProvider{}, &TracerProvider{}} {
		if _, ok := v.(embedded.TracerProvider); ok {
			out = append(out, "yes")
		} else {
			out = append(out, "no")
		}
	}

	var a embedded.TracerProvider = byOrdinary{TracerProvider: 2}
	var b embedded.TracerProvider = &byPointer{providerCore: &providerCore{}}
	var c embedded.TracerProvider = TracerProvider{n: 3}
	return append(out, fmt.Sprint(a.(byOrdinary).TracerProvider, b.(*byPointer).n, c.(TracerProvider).n))
}
