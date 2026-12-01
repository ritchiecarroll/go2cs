package main

import "fmt"

type Box[T any] struct{ V T }

func (b Box[T]) String() string { return fmt.Sprintf("Box(%v)", b.V) }

type IntBox = Box[int]
type Set[T comparable] = map[T]struct{}
type Vec[T any] = []T
type PBox[T any] = *Box[T]

func keys[T comparable](s Set[T]) int { return len(s) }
func first[T any](v Vec[T]) T       { return v[0] }

func main() {
	b := IntBox{4}
	fmt.Println(b, b.String())
	s := Set[string]{"a": {}, "b": {}}
	fmt.Println(keys(s))
	var v Vec[float64] = []float64{1, 2}
	v = append(v, 3)
	fmt.Println(v, len(v), first(v))
	fmt.Printf("%T %T %T\n", b, s, v)
	var p PBox[string] = &Box[string]{"x"}
	p.V = "y"
	fmt.Println(p.V, *p, p.String())
	fmt.Printf("%T\n", p)
}
