// Package lib keeps a caller's slice inside a value it returns (zap's Objects): a write the caller makes to the slice
// afterwards is seen when the value is rendered.
package lib

import "WitnessRetainedSlice/core"

// Field holds a renderer, as zap's Field holds an ArrayMarshaler.
type Field struct {
	Key   string
	Value Renderer
}

// Renderer renders a held value.
type Renderer interface {
	Render() string
}

// Marks converts values to the slice type marks[T] and keeps it: nothing is copied.
func Marks[T core.Marker](key string, values []T) Field {
	return Field{key, marks[T](values)}
}

type marks[T core.Marker] []T

func (ms marks[T]) Render() string {
	s := ""

	for _, m := range ms {
		s += show(m)
	}

	return s
}

func show(m core.Marker) string {
	return m.Mark()
}
