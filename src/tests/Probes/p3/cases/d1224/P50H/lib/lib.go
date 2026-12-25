package lib

import "P50H/inner"

type Span interface {
	inner.Span
	Name() string
}

type span struct {
	inner.Span
	name string
}

func (s span) Name() string { return s.name }

func New(n string) Span { return span{inner.New(n), n} }

func Ask(v any) string {
	if s, ok := v.(Span); ok {
		return s.Name()
	}
	return "no"
}
