package lib

import "fmt"

type Spanner interface{ span() string }
type Sealed interface {
	Open() string
	sealed() string
}
type Tag[T any] interface{ tag() T }

type Real struct{ N string }

func (r Real) span() string   { return r.N + ".lib-span" }
func (r Real) Open() string   { return r.N + ".open" }
func (r Real) sealed() string { return r.N + ".sealed" }

type IntTag struct{ V int }

func (t IntTag) tag() int { return t.V }

func New(n string) Real { return Real{n} }

func AskSpan(v any) string {
	if s, ok := v.(Spanner); ok {
		return s.span()
	}
	return "no"
}
func AskSealed(v any) string {
	if s, ok := v.(Sealed); ok {
		return s.Open() + "+" + s.sealed()
	}
	return "no"
}
func AskTagInt(v any) string {
	if t, ok := v.(Tag[int]); ok {
		return fmt.Sprint(t.tag())
	}
	return "no"
}
func AskTagString(v any) string {
	if t, ok := v.(Tag[string]); ok {
		return t.tag()
	}
	return "no"
}
