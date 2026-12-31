// Package lib has the two receivers in a library, where a method's body stands beside its type and reflect also reads it
// through a method expression (github.com/deckarep/golang-set/v2's two sets, whose Iter returns a one-way channel).
package lib

type Set[V any] interface {
	Iter() <-chan V
	Send() <-chan V
	Pair([2]V) [2]V
}

type safe[V any] struct{ v []V }

type unsafe[V any] struct{ v []V }

func Safe[V any](v ...V) Set[V] { return &safe[V]{v} }

func Unsafe[V any](v ...V) Set[V] { return &unsafe[V]{v} }

// Both send from a goroutine that holds the receiver, so each body takes its receiver as a box.
func (s *safe[V]) Iter() <-chan V {
	c := make(chan V)

	go func() {
		for _, e := range s.v {
			c <- e
		}

		close(c)
	}()

	return c
}

func (u *unsafe[V]) Iter() <-chan V {
	c := make(chan V)

	go func() {
		for _, e := range u.v {
			c <- e
		}

		close(c)
	}()

	return c
}

// A body that takes its receiver by reference.
func (s *safe[V]) Send() <-chan V { return send(s.v) }

func (u *unsafe[V]) Send() <-chan V { return send(u.v) }

func (s *safe[V]) Fill(c chan<- V, a [2]V) { c <- a[1] }

func (u *unsafe[V]) Fill(c chan V, a [3]V) { c <- a[2] }

func (s *safe[V]) Pair(a [2]V) [2]V { return a }

func (u *unsafe[V]) Pair(a [2]V) [2]V { return [2]V{a[1], a[0]} }

// Exprs are the method expressions of both types.
func Exprs[V any]() []any {
	return []any{(*safe[V]).Iter, (*unsafe[V]).Iter, (*safe[V]).Send, (*unsafe[V]).Send, (*safe[V]).Fill, (*unsafe[V]).Fill, (*safe[V]).Pair, (*unsafe[V]).Pair}
}

func send[V any](v []V) <-chan V {
	c := make(chan V, len(v))

	for _, e := range v {
		c <- e
	}

	close(c)

	return c
}
