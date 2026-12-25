package main

import "fmt"

func id[T any](v T) T { return v }

func first[T ~int](v T) T {
	s := id(struct{ V T }{v})
	return s.V
}

func third[T any](v T, mutate func(*T)) (T, T) {
	s := id(struct{ V T }{v})
	d := id(s)
	mutate(&d.V)
	return s.V, d.V
}

func main() {
	fmt.Println(first(1))
	fmt.Println(third([2]int{1, 2}, func(x *[2]int) { x[0] = 9 }))
}
