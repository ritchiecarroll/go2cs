// Package fnlib declares a generic named func type with a method, converted to an interface in ANOTHER package.
package fnlib

import "fmt"

// Marshaler is a qualified type argument for the importing package's generic delegate.
type Marshaler interface{ MarshalLog() string }

// Handler is a generic delegate whose method names no type parameter, so every instantiation
// satisfies an interface that asks for Handle.
type Handler[T any] func(T) string

func (h Handler[T]) Handle(v any) string {
	t, ok := v.(T)
	if !ok {
		return fmt.Sprintf("handler: not a %T", t)
	}
	return h(t)
}

// Getter's method names its type parameter, so exactly one instantiation satisfies a non-generic interface
// asking for Get() of a concrete type: such a pair keeps one adapter per instantiation.
type Getter[T any] func() T

func (g Getter[T]) Get() T { return g() }
