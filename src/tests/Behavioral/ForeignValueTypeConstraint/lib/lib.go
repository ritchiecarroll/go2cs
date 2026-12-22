// Package lib has generics other packages instantiate.
package lib

import (
	"fmt"
	"strings"
)

func Describe[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

func Pick[S fmt.Stringer](first bool, a, b S) S {
	if first {
		return a
	}
	return b
}

func Join[S fmt.Stringer](ss []S) string {
	parts := []string{}
	for _, s := range ss {
		parts = append(parts, s.String())
	}
	return strings.Join(parts, ",")
}

func Variadic[S fmt.Stringer](ss ...S) string { return Join(ss) }

func Both[S fmt.Stringer](a, b S) (S, S, string) { return b, a, Describe(a) + Describe(b) }

func Kind[S fmt.Stringer](s S) string { _ = s.String(); return fmt.Sprintf("%T", s) }

type Server interface{ Serve(int) int }

func Run[S Server](s S, v int) int { return s.Serve(v) }

type HandlerFunc func(int) int

func (h HandlerFunc) Serve(v int) int { return h(v) }

// Zero names S itself.
func Zero[S fmt.Stringer]() string { var s S; return s.String() }

// Set is keyed by S.
type Set[S fmt.Stringer] struct{ m map[string]S }

func (t *Set[S]) Add(s S) {
	if t.m == nil {
		t.m = map[string]S{}
	}
	t.m[s.String()] = s
}

func (t *Set[S]) Len() int { return len(t.m) }
