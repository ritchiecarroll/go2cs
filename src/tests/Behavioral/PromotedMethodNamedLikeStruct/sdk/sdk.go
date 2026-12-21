// Package sdk mirrors go.opentelemetry.io/auto/sdk: unexported structs named like the method they promote from the
// embedded interfaces, through the noop structs.
package sdk

import (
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
