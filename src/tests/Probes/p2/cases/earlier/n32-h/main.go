package main

import "fmt"

type Pipe[T any] func(T) T

func (p Pipe[T]) Run(v T) T { return p(p(v)) }

type runner[T any] interface{ Run(T) T }

type holder[T any] struct{ Pipe[T] }

type plain[T any] struct{ v T }

func (p plain[T]) Run(v T) T { return p.v }

type outer[T any] struct{ plain[T] }

func through[T any](t runner[T], v T) T { return t.Run(v) }

func main() {
	inc := Pipe[int](func(n int) int { return n + 1 })
	fmt.Println(through[int](holder[int]{inc}, 7))
	fmt.Println(through[int](outer[int]{plain[int]{3}}, 7))
}
