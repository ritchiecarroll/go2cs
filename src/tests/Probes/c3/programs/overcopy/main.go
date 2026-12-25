package main

import "fmt"

type A[T any] struct{ V T }
type Over[T any] A[T]
type Pair struct{ A [2]int }
type OverPair Pair

func openOver[T any](a *A[T]) Over[T]   { return Over[T](*a) }
func openBack[T any](a *Over[T]) A[T]   { return A[T](*a) }
func openVar[T any](a *A[T]) (o Over[T]) { o = Over[T](*a); return }

func main() {
	a := A[[2]int]{[2]int{1, 2}}
	o, v := openOver(&a), openVar(&a)
	b := openBack(&o)
	o.V[0], v.V[0], b.V[0] = 5, 6, 7
	fmt.Println(a, o, v, b)
	p := Pair{[2]int{1, 2}}
	q := OverPair(p)
	q.A[0] = 9
	fmt.Println(p, q)
}
