package main

import "fmt"

type Cell[T any] struct{ V T }

func get[T any](m map[string]Cell[T], k string) (Cell[T], bool) {
	v, ok := m[k]
	return v, ok
}

func zero[T any]() Cell[T] {
	var c Cell[T]
	return c
}

func main() {
	m := map[string]Cell[[2]int]{}
	v, ok := get(m, "z")
	fmt.Println(v, ok, zero[[2]int]())
}
