package main

import "fmt"

type Set[T any] struct{ vals []T }

func size(s Set[any]) int { return len(s.vals) }

func main() {
	w := Set[interface{}]{[]interface{}{1}}
	fmt.Println(size(w))
}
