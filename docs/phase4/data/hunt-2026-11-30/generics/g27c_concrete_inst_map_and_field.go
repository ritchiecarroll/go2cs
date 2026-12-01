package main

import "fmt"

type Cell[T any] struct{ V T }

type Pair struct {
	C Cell[[2]int]
}

func main() {
	var c Cell[[2]int]
	m := map[string]Cell[[2]int]{}
	d := m["x"]
	var p Pair
	e := Cell[[2]int]{}
	q := new(Cell[[2]int])
	fmt.Println(c, d, p, e, *q)
}
