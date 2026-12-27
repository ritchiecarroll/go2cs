// Package emb has an interface that only its own types meet, as go.opentelemetry.io's embedded.Span is.
package emb

type Span interface{ span() string }

type Base struct{}

func (Base) span() string { return "emb's" }

// Call runs the span of this package.
func Call(s Span) string { return s.span() }

// CallAny does so where v is a Span.
func CallAny(v any) string {
	if s, ok := v.(Span); ok {
		return s.span()
	}

	return "no Span"
}
