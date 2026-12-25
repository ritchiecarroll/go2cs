package main

import "fmt"

type Any[T any] interface{}

type Box[T any] struct{ v Any[T] }

func wrap[T any](v T) Any[T] { return v }

func show[T any](x Any[T]) string {
	if v, ok := x.(T); ok {
		return fmt.Sprint("is ", v)
	}
	return fmt.Sprintf("not %T", x)
}

func main() {
	fmt.Println(show[int](wrap(3)), show[int]("x"), show[string](wrap("y")))
	b := Box[int]{v: 4}
	fmt.Println(b.v, b)
	var e Any[string]
	fmt.Println(e == nil)
	list := []Any[int]{1, 2, "z"}
	fmt.Println(len(list), list[2])
}
