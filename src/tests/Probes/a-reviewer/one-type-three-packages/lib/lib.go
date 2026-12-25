package lib

import (
	"fmt"
	"strings"
)

type Stringer interface{ String() string }

type Named[T Stringer] struct {
	V T
	N int
}

func (n Named[T]) Label() string { return fmt.Sprint(n.V.String(), "#", n.N) }
func (n *Named[T]) Set(v T)      { n.V = v; n.N++ }

func Make[T Stringer](v T) Named[T] { return Named[T]{v, 1} }
func Show[T Stringer](v T) string   { return "<" + v.String() + ">" }

func Join[T Stringer](xs []T) string {
	var parts []string
	for _, x := range xs {
		parts = append(parts, x.String())
	}
	return strings.Join(parts, ",")
}

func Map[T Stringer, R any](xs []T, f func(T) R) []R {
	var out []R
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

type Labeled interface{ Label() string }

type List[T Stringer] []T

func (l List[T]) String() string { return "[" + Join(l) + "]" }

type Stack[T Stringer] struct{ items []T }

func (s *Stack[T]) Push(v T)     { s.items = append(s.items, v) }
func (s *Stack[T]) Top() T       { return s.items[len(s.items)-1] }
func (s *Stack[T]) Len() int     { return len(s.items) }
func (s *Stack[T]) Dump() string { return Join(s.items) }
