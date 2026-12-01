package main

import "fmt"

type Box[T any] struct{ V T }

func put[T any](v T) Box[T] { return Box[T]{v} }

func main() {
	b := put([2]int{1, 2})
	fmt.Println(b)
	c := b
	c.V[0] = 9
	fmt.Println(b, c)
}
