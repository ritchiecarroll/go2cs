package main

import "fmt"

type Pipe[T any] func(T) T

func (p Pipe[T]) Do(v T) T { return p(p(v)) }

type does[T any] interface{ Do(T) T }

func throughConstraint[P does[T], T any](p P, v T) T { return p.Do(v) }

func throughInterface[T any](p does[T], v T) T { return p.Do(v) }

func main() {
	inc := Pipe[int](func(n int) int { return n + 1 })
	fmt.Println(throughInterface[int](inc, 6))
	fmt.Println(throughConstraint(inc, 5))
}
