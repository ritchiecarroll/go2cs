// The literal nil passed to a generic function whose parameter is a pointer: in a deferred or spawned call, and for a
// pointer to an array whose element type is the function's own.
package main

import "fmt"

type cell struct{ n int }

func report(what string) { fmt.Println(what, recover()) }

func store[T any](p *T, x T) {
	defer report("store")
	*p = x
}

func isNil[T any](what string, p *T, x T) {
	if p != nil {
		*p = x
	}
	fmt.Println(what, p == nil)
}

func signal[T any](p *T, x T, done chan bool) {
	defer func() { done <- recover() != nil }()
	*p = x
}

func both[A, B any](a *A, b *B, x A, y B) {
	fmt.Println(a == nil, b == nil, x, y)
	if a != nil {
		*a = x
	}
	if b != nil {
		*b = y
	}
}

func firstOf[T any](a *[2]T, or T) T {
	if a == nil {
		return or
	}
	return a[0]
}

func sizes[T any](a *[3][2]T, or T) (int, int, T) {
	return len(a), len(a[0]), or
}

func fill[T any](a *[2]T, x T) {
	defer report("fill")
	a[1] = x
}

type set[T any] struct{ items []T }

func (s *set[T]) put(p *T, x T) {
	if p != nil {
		*p = x
	}
	s.items = append(s.items, x)
}

func (s *set[T]) pair(a *[2]T, x T) {
	if a != nil {
		a[0] = x
	}
	s.items = append(s.items, x, x)
}

func within[T any](x T) {
	defer isNil("within", nil, x)
	defer store(nil, x)
	fmt.Println(firstOf(nil, x))
}

func deferred() {
	n := 1
	defer func() { fmt.Println("n", n) }()
	defer store(nil, 1)
	defer store(nil, "s")
	defer store(nil, cell{2})
	defer store((nil), 2.5)
	defer store[any](nil, 3)
	defer store(&n, 4)
	defer isNil("int", nil, 5)
	defer both(nil, &n, "a", 6)
	defer both(&n, nil, 7, cell{8})
	defer fill(nil, 9)
	defer fill(nil, "f")
}

func main() {
	deferred()
	within(10)
	within("w")

	done := make(chan bool)
	go signal(nil, 1, done)
	fmt.Println("go", <-done)
	go signal(nil, cell{1}, done)
	fmt.Println("go", <-done)

	fmt.Println(firstOf(nil, 11), firstOf(nil, "e"), firstOf(nil, cell{12}), firstOf(&[2]int{13, 14}, 15))
	fmt.Println(firstOf[any](nil, 16), firstOf(nil, []int{17}))
	fmt.Println(sizes(nil, 18))
	fill(nil, 19)

	s := &set[int]{}
	s.put(nil, 20)
	s.pair(nil, 21)
	func() {
		defer s.put(nil, 22)
		defer s.pair(nil, 23)
	}()
	fmt.Println(s.items)
}
