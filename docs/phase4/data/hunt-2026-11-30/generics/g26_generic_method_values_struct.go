package main

import "fmt"

type Vec[T interface{ ~int | ~float64 }] struct{ X, Y T }

func (v Vec[T]) Add(o Vec[T]) Vec[T] { return Vec[T]{v.X + o.X, v.Y + o.Y} }
func (v *Vec[T]) Scale(k T)          { v.X *= k; v.Y *= k }

func main() {
	v := Vec[int]{1, 2}
	add := v.Add
	v.X = 100
	fmt.Println(add(Vec[int]{1, 1}))
	sc := v.Scale
	sc(2)
	fmt.Println(v)
	f := Vec[float64].Add
	g := (*Vec[float64]).Scale
	w := Vec[float64]{0.5, 1}
	g(&w, 4)
	fmt.Println(f(w, w))
	vs := []Vec[int]{{1, 1}, {2, 2}}
	for i := range vs {
		vs[i].Scale(3)
	}
	for _, x := range vs {
		x.Scale(10)
	}
	fmt.Println(vs)
}
