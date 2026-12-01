package main

import "fmt"

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Len() int { return len(s.items) }

type Getter[T any] interface{ Get() T }

type box[T any] struct{ v T }

func (b box[T]) Get() T { return b.v }

type Wrapper[T any] struct{ Getter[T] }

func main() {
	var p interface{ Push(int) } = &Stack[int]{}
	p.Push(3)
	p.Push(4)
	fmt.Println(p.(*Stack[int]).Len())

	var g Getter[int] = Wrapper[int]{box[int]{7}}
	fmt.Println(g.Get())

	var wp Getter[int] = &Wrapper[int]{box[int]{8}}
	fmt.Println(wp.Get())
}
