package main

import "fmt"

// a: an unexported generic function's named result, returned unassigned
func named[T any]() (r T) {
	return
}

// b: an unexported generic function's named result assigned on every path
func pick[T any](a, b T, first bool) (r T) {
	if first {
		r = a
	} else {
		r = b
	}
	return
}

// c: the usual stack: the zero is declared first and returned only when empty
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// d: a queue whose Pop has a named result
func (s *Stack[T]) Shift() (v T, ok bool) {
	if len(s.items) == 0 {
		return
	}
	v, s.items = s.items[0], s.items[1:]
	return v, true
}

func main() {
	fmt.Println(named[[2]int]())
	fmt.Println(pick([2]int{1, 1}, [2]int{2, 2}, true))
	s := &Stack[[2]int]{}
	s.Push([2]int{1, 2})
	s.Push([2]int{3, 4})
	fmt.Println(s.Pop())
	fmt.Println(s.Shift())
	_, ok := s.Pop()
	fmt.Println(ok)
}
