package main

import "fmt"

type Shape interface{ Area() float64 }
type sq struct{ s float64 }

func (q *sq) Area() float64 { return q.s * q.s }

func apply[T Shape](xs []T, f func(T) float64) (t float64) {
	for _, x := range xs {
		t += f(x)
	}
	return t
}

func total[T Shape](xs []T) float64 { return apply(xs, T.Area) }

func main() { fmt.Println(total([]*sq{{2}, {3}})) }
