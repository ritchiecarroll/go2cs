// Package lib declares types and the interfaces they satisfy, one side or both generic, and never converts one to the
// other. Another package gives the types as type arguments.
package lib

import (
	"fmt"
	"sort"
)

type Plain interface{ Name() string }

type Merger[E any] interface{ Merge(a, b E) E }

type Lister[T any] interface {
	Len() int
	At(i int) T
}

// Both embeds the generic interface beside a method of its own.
type Both[T any] interface {
	Lister[T]
	Name() string
}

type Keyed[K comparable, V any] interface{ Entry() (K, V) }

type Node struct{ ID int }

// Add is a plain type under a generic interface at a closed argument.
type Add struct{}

func (Add) Merge(a, b int) int { return a + b }

// Pick merges pointers of this package's own type.
type Pick struct{}

func (Pick) Merge(a, b *Node) *Node {
	if a == nil || b != nil && b.ID > a.ID {
		return b
	}
	return a
}

// Tag is a generic type under a plain interface.
type Tag[K comparable] struct{ K K }

func (t Tag[K]) Name() string { return fmt.Sprint("tag ", t.K) }

// Last is a generic type under a generic interface, over its own parameter.
type Last[E any] struct{}

func (Last[E]) Merge(a, b E) E { return b }

// Flip runs another merger with its operands swapped.
type Flip[E any, L Merger[E]] struct{ l L }

func (f Flip[E, L]) Merge(a, b E) E { return f.l.Merge(b, a) }

// Maps merges maps built from its parameters, the form no one record of this package states.
type Maps[K comparable, V any] struct{}

func (Maps[K, V]) Merge(a, b map[K]V) map[K]V {
	out := map[K]V{}
	for _, m := range []map[K]V{a, b} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// Pair takes its parameters in the other order from Keyed's.
type Pair[V any, K comparable] struct {
	V V
	K K
}

func (p Pair[V, K]) Entry() (K, V) { return p.K, p.V }

// Seq is a defined slice, and Words a plain one that promotes nothing.
type Seq[T any] []T

func (s Seq[T]) Len() int { return len(s) }

func (s Seq[T]) At(i int) T { return s[i] }

func (s Seq[T]) Name() string { return "seq" }

type Words []string

func (w Words) Len() int { return len(w) }

func (w Words) At(i int) string { return w[i] }

// Named promotes both methods of its embedded slice.
type Named[T any] struct {
	Seq[T]
	Title string
}

// Counter has its method on the pointer, so only *Counter satisfies the interface.
type Counter struct{ N int }

func (c *Counter) Name() string { return fmt.Sprint("counter ", c.N) }

func Reduce[L Merger[E], E any](es ...E) (e E) {
	var l L
	for _, x := range es {
		e = l.Merge(e, x)
	}
	return e
}

func Call[T Plain](t T) string { return t.Name() }

func All[S Lister[T], T any](s S) (out []T) {
	for i := range s.Len() {
		out = append(out, s.At(i))
	}
	return out
}

func Title[S Both[T], T any](s S) string { return fmt.Sprint(s.Name(), s.Len()) }

func Index[E Keyed[K, V], K comparable, V any](es ...E) string {
	m := map[K]V{}
	for _, e := range es {
		k, v := e.Entry()
		m[k] = v
	}
	var lines []string
	for k, v := range m {
		lines = append(lines, fmt.Sprint(k, "=", v))
	}
	sort.Strings(lines)
	return fmt.Sprint(lines)
}
