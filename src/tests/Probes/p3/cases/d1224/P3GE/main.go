package main

import "fmt"

func id[T any](v T) T { return v }

func first[T ~int](v T) T {
	p := id(&struct{ V T }{v})
	return p.V
}

func second[T any](v T) T {
	p := id(&struct{ V T }{v})
	c := *p
	return c.V
}

func main() {
	fmt.Println(first(1), second([2]int{1, 2}))
}
