// Package noop mirrors go.opentelemetry.io/otel/trace/noop: structs that embed the embedded interfaces.
package noop

import "PromotedMethodNamedLikeStruct/embedded"

type Span struct{ embedded.Span }

func (Span) Name() string { return "noop" }

type Tracer struct{ embedded.Tracer }

type TracerProvider struct{ embedded.TracerProvider }
