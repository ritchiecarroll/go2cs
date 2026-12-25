package main

import "fmt"

type A[T any] struct{ V T }
type B[T any] struct{ V T }

func toA[T any](b B[T]) A[T]    { return A[T](b) }
func toAP[T any](b *B[T]) A[T]  { a := A[T](*b); return a }
func into[T any](b *B[T]) []A[T] { return []A[T]{A[T](*b)} }

func main() {
	b := B[[2]int]{[2]int{1, 2}}
	x, y, z := toA(b), toAP(&b), into(&b)
	b.V[0] = 9
	fmt.Println(x, y, z, b)
	x.V[1], y.V[1], z[0].V[1] = 7, 8, 6
	fmt.Println(x, y, z, b)
	c := A[[2]int](b)
	c.V[0] = 5
	fmt.Println(c, b)
}
