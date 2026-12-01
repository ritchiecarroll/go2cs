package main

import "fmt"

type List[T any] struct {
	items []T
}

func (l *List[T]) Add(v T) { l.items = append(l.items, v) }

type Ints = List[int]
type Of[T any] = List[T]
type Set[K comparable] = map[K]struct{}

func main() {
	var a Ints
	a.Add(1)
	var b Of[string]
	b.Add("x")
	s := Set[string]{"k": {}}
	_, ok := s["k"]
	fmt.Println(a.items, b.items, len(s), ok)
	fmt.Printf("%T %T\n", a, b)
}
