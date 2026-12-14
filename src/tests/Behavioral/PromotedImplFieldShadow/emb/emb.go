// Package emb declares an interface that implementations EMBED and never satisfy by a method of their own, as
// go.opentelemetry.io/otel/trace/embedded.Span does: its one method is unexported, so only a type that embeds it
// can carry it.
package emb

type Span interface{ span() }
