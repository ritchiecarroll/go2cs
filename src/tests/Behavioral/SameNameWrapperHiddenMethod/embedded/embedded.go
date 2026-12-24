// Package embedded has the interface that no other package can implement but by embedding it.
package embedded

type Span interface{ span() string }

type sealed string

func (s sealed) span() string { return string(s) }

// New returns a Span.
func New(name string) Span { return sealed(name) }

// Read asks v for the hidden method.
func Read(v any) string {
	if s, ok := v.(Span); ok {
		return s.span()
	}

	return "no"
}
