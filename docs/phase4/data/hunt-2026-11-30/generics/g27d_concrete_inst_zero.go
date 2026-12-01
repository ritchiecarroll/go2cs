package main

import "fmt"

type Cell[T any] struct{ V T }

func main() {
	var c Cell[[2]int]
	e := Cell[[2]int]{}
	q := new(Cell[[2]int])
	s := make([]Cell[[2]int], 1)
	fmt.Println(c, e, *q, s, len(c.V))
}
