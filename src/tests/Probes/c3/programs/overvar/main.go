package main

import "fmt"

type A[T any] struct{ V T }
type Over[T any] A[T]

func open[T any](a *A[T]) (o Over[T]) { o = Over[T](*a); return }
func main() {
	a := A[[2]int]{[2]int{1, 2}}
	o := open(&a)
	o.V[0] = 5
	fmt.Println(a, o)
}
