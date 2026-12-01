package main

import "fmt"

type Box[T any] struct{ Val T }

func (b Box[T]) Get() T       { return b.Val }
func (b *Box[T]) Set(v T)     { b.Val = v }
func (b Box[T]) With(o T) []T { return []T{b.Val, o} }
func (b Box[T]) Name() string { return "box" }

type Pair[K comparable, V any] struct {
	Box[V]
	Key K
}

type Named struct{ Pair[string, []int] }

type Mid[E any] struct{ Box[E] }
type Outer[E any] struct{ Mid[E] }

type Getter[T any] interface{ Get() T }

// parameter names swapped on the way down
type Box2[A, B any] struct {
	First  A
	Second B
}
type Swap[A, B any] struct{ Box2[B, A] }
type NS struct{ Swap[string, int] }

// three levels, the argument is a composite of the parameter
type A3[T any] struct{ X T }
type B3[U any] struct{ A3[[]U] }
type C3[K comparable, V any] struct{ B3[map[K]V] }
type D3 struct{ C3[string, int] }

// a pointer embed on the way down
type PtrMid[E any] struct{ *Box[E] }
type PO struct{ PtrMid[int] }

func main() {
	n := Named{Pair[string, []int]{Box[[]int]{[]int{1, 2}}, "k"}}
	n.Set(append(n.Get(), 3))
	var g Getter[[]int] = n
	fmt.Println(n.Get(), n.With(nil), n.Name(), g.Get())

	o := Outer[float64]{Mid[float64]{Box[float64]{1.5}}}
	o.Set(o.Get() * 2)
	fmt.Println(o.Get(), o.Name())

	ns := NS{Swap[string, int]{Box2[int, string]{1, "one"}}}
	ns.First++
	fmt.Println(ns.First, ns.Second)

	d := D3{}
	d.X = append(d.X, map[string]int{"a": 1})
	fmt.Println(d.X)

	po := PO{PtrMid[int]{&Box[int]{7}}}
	po.Val++
	fmt.Println(po.Val, po.Get())
}
