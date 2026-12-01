package main

import "fmt"

func run[T any](v T) {
	type L[K any] struct{ K K }
	l := L[T]{v}
	fmt.Println(l.K)
}

func main() {
	type L[K any] struct {
		K K
		n int
	}
	l := L[int]{K: 4}
	l.n++
	fmt.Println(l.K, l.n)
	run("s")
}
