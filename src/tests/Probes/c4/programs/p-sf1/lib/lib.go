package lib

import (
	"fmt"
	"slices"

	"sf1/util"
)

type Merger[E any] interface{ Merge(a, b E) E }
type Maps[K comparable, V any] struct{}

func (Maps[K, V]) Merge(a, b map[K]V) map[K]V { return map[K]V{} }
func Join[L Merger[E], E any](l L, a, b E) E  { return l.Merge(a, b) }

type Keyed interface {
	comparable
	String() string
}

func Each[S fmt.Stringer](f func(S), s S) { f(s) }
func Has[K Keyed](ks []K, k K) bool        { return slices.Contains(ks, k) }
func Expr[K Keyed](k K) string             { f := K.String; return f(k) }
func Sw[K Keyed](k K) bool                 { switch any(k).(type) { case K: return true }; return false }
func Zed[K Keyed](k K) bool                { return util.Zero[K]() == k }
func Describe[S fmt.Stringer](s S) string  { return s.String() }

type A interface{ seal() string }
type Decr interface{ Dec() string }
type Base struct{}

func (Base) Dec() string { return "base" }

type Str struct{ S string }
