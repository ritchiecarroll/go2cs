package main

import "fmt"

type List[T any] struct{ items []T }

func (l *List[T]) Push(v T) *List[T] { l.items = append(l.items, v); return l }
func (l List[T]) Len() int           { return len(l.items) }
func (l List[T]) Map(f func(T) T) List[T] {
	var r List[T]
	for _, v := range l.items {
		r.items = append(r.items, f(v))
	}
	return r
}

type Ints List[int]

func main() {
	var l List[int]
	l.Push(1).Push(2).Push(3)
	f := l.Push
	f(4)
	g := (*List[int]).Push
	g(&l, 5)
	h := List[int].Len
	fmt.Println(h(l), l.items)
	m := l.Map(func(i int) int { return i * 10 })
	fmt.Println(m.items, l.items)
	x := Ints(l)
	fmt.Println(len(x.items), x.items)
	var s List[string]
	s.Push("a")
	fmt.Println(s.Len(), s)
}
