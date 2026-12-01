package main

import "fmt"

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
func (s Stack[T]) Len() int { return len(s.items) }

type Queue[T any] struct{ head, tail []T }

func (q *Queue[T]) Put(v T) { q.tail = append(q.tail, v) }
func (q *Queue[T]) Get() (T, bool) {
	if len(q.head) == 0 {
		for len(q.tail) > 0 {
			n := len(q.tail) - 1
			q.head = append(q.head, q.tail[n])
			q.tail = q.tail[:n]
		}
	}
	var zero T
	if len(q.head) == 0 {
		return zero, false
	}
	n := len(q.head) - 1
	v := q.head[n]
	q.head = q.head[:n]
	return v, true
}

type point struct{ x, y int }

func main() {
	var s Stack[string]
	s.Push("a")
	s.Push("b")
	v, ok := s.Pop()
	fmt.Println(v, ok, s.Len())
	var ps Stack[point]
	ps.Push(point{1, 2})
	p, _ := ps.Pop()
	_, ok = ps.Pop()
	fmt.Println(p, ok)
	var q Queue[*point]
	q.Put(&point{3, 4})
	q.Put(nil)
	a, _ := q.Get()
	b, okb := q.Get()
	c, okc := q.Get()
	fmt.Println(*a, b == nil, okb, c == nil, okc)
}
