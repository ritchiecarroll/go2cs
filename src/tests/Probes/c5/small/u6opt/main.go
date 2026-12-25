package main

import "fmt"

type Option[T any] interface{ Has() bool }
type None struct{}

func (None) Has() bool { return false }

func find[T any]() Option[T] { return None{} }

type runner[T any] interface{ Run(T) T }
type Pipe[T any] func(T) T

func (p Pipe[T]) Run(v T) T { return p(v) }

type job[T any] struct{ Pipe[T] }

func main() {
	fmt.Println(find[int]().Has())
	var r runner[int] = job[int]{func(i int) int { return i + 1 }}
	fmt.Println(r.Run(2))
}
