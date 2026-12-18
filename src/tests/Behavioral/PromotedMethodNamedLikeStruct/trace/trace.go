package trace

import "PromotedMethodNamedLikeStruct/embedded"

type Span interface {
	embedded.Span
	Name() string
}

type Tracer interface {
	embedded.Tracer
	Start(name string) Span
}

type TracerProvider interface {
	embedded.TracerProvider
	Tracer(name string) Tracer
}
