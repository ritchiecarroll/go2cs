package main

import "fmt"

type Container[T any] interface {
	Put(T)
	All() []T
}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Put(v T)  { s.items = append(s.items, v) }
func (s *Stack[T]) All() []T { return s.items }

type Queue[T any] struct{ items []T }

func (q *Queue[T]) Put(v T)  { q.items = append([]T{v}, q.items...) }
func (q *Queue[T]) All() []T { return q.items }

func Fill[T any](c Container[T], vs ...T) Container[T] {
	for _, v := range vs {
		c.Put(v)
	}
	return c
}

func main() {
	var c Container[string] = &Stack[string]{}
	Fill(c, "a", "b", "c")
	fmt.Println(c.All())
	d := Fill[int](&Queue[int]{}, 1, 2, 3)
	fmt.Println(d.All())
	_, ok := d.(*Queue[int])
	_, ok2 := d.(*Stack[int])
	fmt.Println(ok, ok2)
	put := c.Put
	put("z")
	fmt.Println(len(c.All()), c.All()[3])
}
