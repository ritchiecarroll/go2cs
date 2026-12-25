package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *Stack[T]) Peek() T  { return s.items[len(s.items)-1] }
func main() {
	var s Stack[[2]int]
	a := [2]int{1, 2}
	s.Push(a)
	a[0] = 9
	b := s.Peek()
	b[1] = 8
	fmt.Println(s.items, a, b)
}
