package main

import "fmt"

type Age int

func (a Age) Less(b Age) bool { return a < b }

type Name string

func (n Name) Into(k int) int { return k + len(n) }

type lesser[T any] interface {
	Less(T) bool
}

type into[K any] interface {
	Into(K) K
}

func minOf[T lesser[T]](a, b T) T {
	if b.Less(a) {
		return b
	}
	return a
}

func apply[K any, T into[K]](v T, k K) K { return v.Into(k) }

func main() {
	fmt.Println(minOf(Age(4), Age(3)), apply(Name("abc"), 2), apply[int](Name("z"), 1))
}
