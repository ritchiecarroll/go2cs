package lib

import "fmt"

type G[T any] interface {
	Get() T
	set(T) string
}
type H[T any] interface {
	G[T]
	Other() string
}
type Val[T any] struct{ V T }

func (v Val[T]) Get() T         { return v.V }
func (v Val[T]) set(t T) string { return fmt.Sprint("set ", t, " over ", v.V) }
func (v Val[T]) Other() string  { return "other" }

func Ask[T any](v any, t T) string {
	r := ""
	if g, ok := v.(G[T]); ok {
		r += fmt.Sprint(g.Get(), " ", g.set(t))
	}
	if g, ok := v.(H[T]); ok {
		r += fmt.Sprint(" ", g.Other(), " ", g.set(t))
	}
	return r
}

func NewH[T any](t T) H[T] { return Val[T]{t} }
