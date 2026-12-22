package boxlib

// Keyed is satisfied by an Entry whose K is string, and by no other.
type Keyed interface{ Key() string }

type Entry[K comparable, V any] struct {
	K K
	V V
}

func (e Entry[K, V]) Key() K { return e.K }

// Conv's second argument is fixed by Fixed's method, its first is Fixed's own parameter.
type Conv[T, R any] interface{ Do(T) R }

type Fixed[T any] struct{ N int }

func (f *Fixed[T]) Do(T) int {
	f.N++
	return f.N
}

// Named reaches Wrap through the struct it embeds.
type Named interface{ Name() string }

type Inner struct{ S string }

func (i Inner) Name() string { return i.S }

type Wrap[T any] struct {
	Inner
	V T
}

// Tagged names its type parameter in no method.
type Tagged[T any] interface{ Tag() string }

type Same[A, B any] struct{ S string }

func (s Same[A, B]) Tag() string { return s.S }
