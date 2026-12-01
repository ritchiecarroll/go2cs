package main

import "fmt"

type Set[T comparable] = map[T]struct{}

type Vec[T any] = []T

type Pt[T any] struct{ X, Y T }

type IntPt = Pt[int]

type PtOf[T any] = Pt[T]

func keys[T comparable](s Set[T]) int { return len(s) }

func main() {
	s := Set[string]{"a": {}, "b": {}}
	s["c"] = struct{}{}
	fmt.Println(keys(s))
	var v Vec[float64] = []float64{1.5}
	v = append(v, 2.5)
	fmt.Println(v, len(v))
	p := IntPt{1, 2}
	var q PtOf[int] = p
	q.X = 5
	fmt.Println(p, q)
	fmt.Printf("%T %T\n", p, q)
}
