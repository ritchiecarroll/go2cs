package main

import "fmt"

type List[T any] struct{ items []T }

func (l *List[T]) Push(v T) *List[T] { l.items = append(l.items, v); return l }
func (l List[T]) Len() int        { return len(l.items) }
func (l List[T]) Map(f func(T) T) List[T] {
	out := List[T]{}
	for _, v := range l.items {
		out.items = append(out.items, f(v))
	}
	return out
}

type Ints = List[int]

func main() {
	var l Ints
	l.Push(1).Push(2).Push(3)
	m := l.Map(func(x int) int { return x * 10 })
	fmt.Println(l.Len(), l.items, m.items)
	push := l.Push
	push(4)
	length := List[int].Len
	fmt.Println(length(l), l.items)
	pm := (*List[int]).Push
	pm(&l, 5)
	fmt.Println(l.items)
}
