package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *Stack[T]) Pop() (T, bool) {
	var z T
	if len(s.items) == 0 {
		return z, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

type Pusher[T any] interface {
	Push(T)
	Pop() (T, bool)
}

func Fill[T any](p Pusher[T], vs ...T) {
	for _, v := range vs {
		p.Push(v)
	}
}

func main() {
	s := &Stack[string]{}
	Fill[string](s, "a", "b")
	var p interface{ Push(int) } = &Stack[int]{}
	p.Push(3)
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
	fmt.Println(p.(*Stack[int]).items)
}
