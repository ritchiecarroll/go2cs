// Package trace has an interface that embeds another package's sealed one, as go.opentelemetry.io/otel/trace does.
package trace

import "SameNameWrapperHiddenMethod/embedded"

type Span interface {
	embedded.Span
	Name() string
	End()
}

type span struct {
	embedded.Span
	name string
}

func (s span) Name() string { return s.name }
func (span) End()           {}

func New(name string) Span { return span{embedded.New("sealed " + name), name} }

// Mark is a sealed interface of this package's own.
type Mark interface {
	mark() string
	Text() string
}

type mark string

func (m mark) mark() string { return "mark of " + string(m) }
func (m mark) Text() string { return string(m) }

func NewMark(name string) Mark { return mark(name) }

func ReadMark(v any) string {
	if m, ok := v.(Mark); ok {
		return m.mark()
	}

	return "no"
}
