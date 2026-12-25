package main

import "fmt"

type A[T any] struct{ V T }
type Over[T any] A[T]

func id[T any](o *Over[T]) Over[T] { return *o }
func main() {
	a := Over[[2]int]{[2]int{1, 2}}
	o := id(&a)
	o.V[0] = 5
	fmt.Println(a, o)
}
