package lib

import (
	"fmt"
	"slices"

	"ForeignValueConstraintBody/util"
)

// The functions below can tell a type from the interface it implements, by their signature or in their body.

func Each[S fmt.Stringer](f func(S), s S) string {
	f(s)
	return s.String()
}

func Outer[S fmt.Stringer](s S) string { return Each(func(S) {}, s) }

func Has[K Keyed](ks []K, k K) bool { return slices.Contains(ks, k) && k.String() != "" }

func At[K Keyed](ks []K, k K) int {
	_ = k.String()
	return slices.Index(ks, k)
}

func Expr[K Keyed](k K) string {
	f := K.String
	return f(k)
}

func Is[K Keyed](k K, v any) string {
	switch v.(type) {
	case K:
		return k.String()
	}
	return "other"
}

func Blank[K Keyed](k K) bool { return k == util.Zero[K]() || k.String() == "" }

func Names[T fmt.Stringer](get func(int) T, n int) (out []string) {
	for i := range n {
		out = append(out, get(i).String())
	}
	return
}

type Option[T fmt.Stringer] func(*T) string

func Apply[T fmt.Stringer](v T, options ...Option[T]) string {
	s := v.String()
	for _, o := range options {
		s += o(&v) + v.String()
	}
	return s
}

// Same has comparable beside a method, and an interface satisfies it.
func Same[T interface {
	comparable
	String() string
}](a, b T) (s string) {
	defer func() {
		if e := recover(); e != nil {
			s = fmt.Sprint("panic ", e)
		}
	}()
	return fmt.Sprint(a == b, " ", b.String())
}

type Box[T Keyed] struct{ V T }

func (b Box[T]) Is(v T) bool { return b.V == v && b.V.String() == v.String() }

// Named has the method from an interface that it embeds.
type Named struct{ fmt.Stringer }
