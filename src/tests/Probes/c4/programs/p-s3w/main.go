package main

import "fmt"

type point struct{ X, Y int }
type celsiusPoint struct{ X, Y int }

func scale[T ~struct{ X, Y int }](v T, get func(T) point, make func(point) T) T {
	p := get(v)
	p.X *= 2
	return make(p)
}

func double(p point) point { p.Y *= 2; return p }

func empty[T ~struct{ X, Y int }](v T) (T, bool) { return T{}, v == T{} }

func main() {
	fmt.Println(scale(celsiusPoint{1, 2}, func(c celsiusPoint) point { return point(c) }, func(p point) celsiusPoint { return celsiusPoint(p) }))
	v := celsiusPoint{1, 2}
	fmt.Println(celsiusPoint(double(point(v))))
	fmt.Println(empty(v))
}
