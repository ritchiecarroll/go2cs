// Package trace has the interface an implementation embeds the marker for, as OpenTelemetry's trace does.
package trace

import "pe1/embedded"

type Span interface {
	embedded.Span
	End() string
	SetName(name string)
}

type noopSpan struct {
	embedded.Span
	name string
}

func (s *noopSpan) End() string         { return "end " + s.name }
func (s *noopSpan) SetName(name string) { s.name = name }

func Start(name string) Span { return &noopSpan{name: name} }

func Finish(s Span) string { return "finish " + s.End() }

func IsSpan(v any) bool { _, ok := v.(Span); return ok }

func IsMarker(v any) bool { _, ok := v.(embedded.Span); return ok }
