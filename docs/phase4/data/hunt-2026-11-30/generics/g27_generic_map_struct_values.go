package main

import "fmt"

type Cell[T any] struct{ V T }

type Table[K comparable, T any] struct {
	m map[K]Cell[T]
}

func NewTable[K comparable, T any]() *Table[K, T] { return &Table[K, T]{m: map[K]Cell[T]{}} }
func (t *Table[K, T]) Put(k K, v T) { t.m[k] = Cell[T]{v} }
func (t *Table[K, T]) Get(k K) (T, bool) {
	c, ok := t.m[k]
	return c.V, ok
}

func main() {
	t := NewTable[string, [2]int]()
	t.Put("a", [2]int{1, 2})
	v, ok := t.Get("a")
	v[0] = 50
	v2, _ := t.Get("a")
	z, ok2 := t.Get("zz")
	fmt.Println(v, v2, ok, z, ok2)
	s := NewTable[int, []string]()
	s.Put(1, []string{"x"})
	q, _ := s.Get(1)
	q[0] = "y"
	q2, _ := s.Get(1)
	fmt.Println(q2)
}
