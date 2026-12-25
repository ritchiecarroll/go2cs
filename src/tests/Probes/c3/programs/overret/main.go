package main

import "fmt"

type A[T any] struct{ V T }
type Over[T any] A[T]

func open[T any](a *A[T]) Over[T] { return Over[T](*a) }
func back[T any](a *Over[T]) A[T] { return A[T](*a) }
func main() {
	a := A[[2]int]{[2]int{1, 2}}
	o := open(&a)
	b := back(&o)
	o.V[0], b.V[0] = 5, 7
	fmt.Println(a, o, b)
	fmt.Println(open(&A[int]{3}), back(&Over[string]{"s"}))
}
