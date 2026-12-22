// Package lib declares generic functions over method constraints for another package's types.
package lib

type Mover[T any] interface{ Move(T) T }

func Walk[T any, M Mover[T]](m M, v T) T { return m.Move(v) }

type Lener interface{ Len() int }

func Size[T Lener](v T) int { return v.Len() }

func Inner[T interface{ Len() int }](v T) int { return v.Len() }

// Sealed has a method only this package can declare or call.
type Sealed[T any] interface {
	seal(T) T
	Open() T
}

// Base gives a type of another package the unexported method, when that type embeds it.
type Base struct{ Sum int }

func (b *Base) seal(v int) int { b.Sum += v; return b.Sum }
func (b *Base) Open() int      { return b.Sum }

// Marked is not generic, and its unexported method has no result.
type Marked interface {
	mark(note string)
	Open() int
}

func (b *Base) mark(note string) { b.Sum += len(note) }

func Mark[T Marked](v T) int { v.mark("note"); return v.Open() }

func Use[T any, S Sealed[T]](s S, v T) (T, T) { return s.seal(v), s.Open() }
func Last[T any, S Sealed[T]](s S, v T) T     { s.seal(v); return s.Open() }

// Zeroed and ZeroedOf compare the zero value of their type parameter, so both take a shape witness.
func Zeroed[T Marked](v T) (int, bool) {
	var z T
	v.mark("zero")
	return v.Open(), any(z) == nil
}

func ZeroedOf[E any, T Sealed[E]](v T, e E) (E, bool) {
	var z T
	return v.seal(e), any(z) == nil
}

// Ordered names its own type parameter, so a function over it takes a shape witness too.
type Ordered[T any] interface {
	mark(note string)
	Before(T) bool
}

func First[T Ordered[T]](a, b T) T {
	a.mark("a")
	b.mark("bb")
	if b.Before(a) {
		return b
	}
	return a
}
