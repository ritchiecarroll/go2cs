// In a generic function a method value takes a number of the counter that names the function literals. A loop over a
// function is a call of it, so `range b.All` takes none, in every form of the loop. With a defer in its body the loop stays
// one in C# (it runs on a coroutine), and the converter sees the method value there as written.
package main

import "fmt"

type ring[T any] struct{ v T }

//go:noinline
func (r *ring[T]) All(yield func(int, T) bool) { yield(0, r.v) }

//go:noinline
func (r ring[T]) Values(yield func(T) bool) { yield(r.v) }

//go:noinline
func (r *ring[T]) Use(int) {}

//go:noinline
func (r *ring[T]) Iter() func(yield func(T) bool) { return r.Values }

type holder[T any] struct{ *ring[T] }

//go:noinline
func once[T any](yield func(T) bool) { var zero T; yield(zero) }

//go:noinline
func overMethod[T any](v T) {
	r := &ring[T]{v}

	for range r.All {
		defer r.Use(1)
	}

	run(func() { fmt.Println("after a loop over a method:", who()) })
}

//go:noinline
func deferredLiteral[T any](v T) {
	r := &ring[T]{v}

	for range r.All {
		defer func() { fmt.Println("deferred in the loop:", who()) }()
	}

	run(func() { fmt.Println("after the deferring loop:", who()) })
}

//go:noinline
func methodValueAfter[T any](v T) {
	r := &ring[T]{v}

	for range r.All {
		defer r.Use(1)
	}

	use := r.Use
	use(1)
	run(func() { fmt.Println("after a loop and a method value:", who()) })
}

//go:noinline
func overOthers[T any](v T) {
	r := ring[T]{v}

	for range r.Values {
		defer r.Use(1)
	}

	run(func() { fmt.Println("after a value receiver:", who()) })

	for range once[T] {
		defer r.Use(1)
	}

	run(func() { fmt.Println("after an instance:", who()) })

	for range (holder[T]{&r}).All {
		defer r.Use(1)
	}

	run(func() { fmt.Println("after a promoted method:", who()) })

	for range (func() *ring[T] { return &r }()).All {
		defer r.Use(1)
	}

	run(func() { fmt.Println("after a literal in the receiver:", who()) })

	for range r.All {
		for range r.Values {
			defer r.Use(1)
		}

		for range r.Values {
		}
	}

	run(func() { fmt.Println("after nested loops:", who()) })

	for range r.All {
		go r.Use(1)
	}

	run(func() { fmt.Println("after a loop without a defer:", who()) })
}

// A type declared in a generic function is another one in each instance, so a method of ring[pair] is such a value too. The
// calls and the receiver without a type parameter take no number with or without the loop.
//
//go:noinline
func overLocalTypeAndCalls[T any](v T) {
	type pair struct{ a, b T }
	r := &ring[pair]{pair{v, v}}

	for range r.All {
		defer r.Use(1)
	}

	run(func() { fmt.Println("after a type of the function:", who()) })

	for range r.Iter() {
		defer r.Use(1)
	}

	run(func() { fmt.Println("after an iterator from a call:", who()) })

	fixed := &ring[int]{1}

	for range fixed.All {
		defer fixed.Use(1)
	}

	run(func() { fmt.Println("after a receiver without type parameters:", who()) })

	for range r.All {
		break
	}

	run(func() {
		for range r.All {
			defer r.Use(1)
		}

		run(func() { fmt.Println("in a literal, after its loop:", who()) })
	})
}

func rangesOverFunctions() {
	overMethod(1)
	deferredLiteral("x")
	methodValueAfter(2.5)
	overOthers(1)
	overLocalTypeAndCalls(1)
}
