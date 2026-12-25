package main

import "fmt"

type A[T ~[5]int] struct{ val T }
type B[T any] struct{ val T }
type C[T ~[5]int | ~[6]int] struct{ val T }

func zero[T ~[5]int]() T { var x T; return x }
func zeroAny[T any]() T  { var x T; return x }

func (a A[T]) n() int { return len(a.val) }

func main() {
	fmt.Println(zero[[5]int](), zeroAny[[5]int]())
	var a A[[5]int]
	fmt.Println(len(a.val), a.n(), a)
	a.val[1] = 3
	fmt.Println(a)
	var b B[[5]int]
	fmt.Println(len(b.val), b)
	var c C[[6]int]
	fmt.Println(len(c.val), c)
	e := A[[5]int]{}
	f := new(A[[5]int])
	g := make([]A[[5]int], 2)
	fmt.Println(e, *f, g)
}
