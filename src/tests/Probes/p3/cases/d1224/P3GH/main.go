package main

import "fmt"

func id[T any](v T) T { return v }

func first[T ~int](v T) T {
	p := id(&struct{ V T }{v})
	return p.V
}

func third[T any](v T, mutate func(*T)) (T, T) {
	p := id(&struct{ V T }{v})
	d := id(*p)
	mutate(&d.V)
	return p.V, d.V
}

func main() {
	fmt.Println(first(1))
	fmt.Println(third([2]int{1, 2}, func(x *[2]int) { x[0] = 9 }))
}
