package main

import "fmt"

func id[T any](v T) T { return v }

func first[T ~int](v T) T {
	p := id(&struct{ V T }{v})
	return p.V
}

func second[T any](v T, mutate func(*T)) (T, T) {
	p := id(&struct{ V T }{v})
	c := *p
	mutate(&c.V)
	return p.V, c.V
}

func main() {
	fmt.Println(first(1))
	fmt.Println(second([2]int{1, 2}, func(x *[2]int) { x[0] = 9 }))
}
