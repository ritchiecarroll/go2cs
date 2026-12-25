package main

import (
	"fmt"
	"iter"
)

type Stack[T any] struct{ xs []T }

func (s *Stack[T]) Push(x T) { s.xs = append(s.xs, x) }
func (s *Stack[T]) Pop() (T, bool) { var zero T; if len(s.xs) == 0 { return zero, false }; x := s.xs[len(s.xs)-1]; s.xs = s.xs[:len(s.xs)-1]; return x, true }

type Cell[T any] struct{ V T }
type A2 [2]int

func try(n string, f func()) { defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }(); f() }
func fz[T any]() T { var z T; return z }
func mks[T any]() []T { return make([]T, 1) }
func has[K comparable, V any](m map[K]V, k K) bool { _, ok := m[k]; return ok }

type Cache[K comparable, V any] struct{ m map[K]V }

func (c *Cache[K, V]) Get(k K) (v V, ok bool) { v, ok = c.m[k]; return }

func main() {
	try("stack", func() { var s Stack[[2]int]; s.Push([2]int{1, 2}); fmt.Println(s.Pop()) })
	try("stackA2", func() { var s Stack[A2]; s.Push(A2{1, 2}); fmt.Println(s.Pop()) })
	try("fz", func() { fmt.Println(len(fz[[2]int]())) })
	try("mks", func() { fmt.Println(len(mks[[2]int]()[0])) })
	try("cell", func() { var c Cell[[2]int]; fmt.Println(len(c.V)) })
	try("cellA2", func() { var c Cell[A2]; fmt.Println(len(c.V)) })
	try("cellset", func() { c := Cell[[2]int]{V: [2]int{}}; fmt.Println(len(c.V)) })
	try("cellptr", func() { var c Cell[*[2]int]; fmt.Println(c.V == nil) })
	try("cache", func() { c := Cache[string, [2]int]{map[string][2]int{"a": {1, 2}}}; fmt.Println(c.Get("a")) })
	try("has", func() { fmt.Println(has(map[string][2]int{"a": {1, 2}}, "b")) })
	try("pull", func() { n, stop := iter.Pull(func(y func([2]int) bool) { y([2]int{1, 2}) }); defer stop(); fmt.Println(n()) })
}
