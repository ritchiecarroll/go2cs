// Package embedded mirrors go.opentelemetry.io/otel/trace/embedded: interfaces whose unexported method keeps other
// packages from implementing them except by embedding.
package embedded

type Span interface{ span() }

type Tracer interface{ tracer() }

type TracerProvider interface{ tracerProvider() }
