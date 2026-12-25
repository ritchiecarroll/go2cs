package main

import (
	"fmt"
)

type Pipe[T any] func(T) T

func (p Pipe[T]) Run(v T) T { return p(p(v)) }

// Set is reached through the address of the embedding struct.
func (p *Pipe[T]) Set(f func(T) T) { *p = f }

type runner[T any] interface{ Run(T) T }

type setter[T any] interface {
	runner[T]
	Set(func(T) T)
}

type holder[T any] struct{ Pipe[T] }

type plain[T any] struct{ v T }

func (p plain[T]) Run(v T) T { return p.v }

type outer[T any] struct{ plain[T] }

// two levels
type deep[T any] struct {
	holder[T]
	n int
}

// the embed's argument is the second parameter
type second[K comparable, V any] struct {
	Pipe[V]
	key K
}

func (p Pipe[E]) Alt(v E) E { return p(v) }

func (p plain[E]) Alt(v E) E { return p.v }

type alter[T any] interface{ Alt(T) T }

type secondPlain[K comparable, V any] struct {
	plain[V]
	key K
}

// a pointer embed
type byPointer[T any] struct{ *Pipe[T] }

// its own method shadows the promoted one
type shadow[T any] struct{ Pipe[T] }

func (s shadow[T]) Run(v T) T { return v }

func through[T any](t runner[T], v T) T { return t.Run(v) }

func wrap[T any](f func(T) T) runner[T] { return holder[T]{f} }

func main() {
	inc := Pipe[int](func(n int) int { return n + 1 })
	dup := Pipe[string](func(s string) string { return s + s })
	fmt.Println(through[int](holder[int]{inc}, 7), through[string](holder[string]{dup}, "a"))
	fmt.Println(through[int](outer[int]{plain[int]{3}}, 7))
	fmt.Println(through[int](deep[int]{holder[int]{inc}, 1}, 7), through[int](&deep[int]{holder[int]{inc}, 1}, 8))
	fmt.Println(through[int](second[string, int]{inc, "k"}, 1), through[string](second[string, string]{dup, "k"}, "b"))
	fmt.Println(through[int](byPointer[int]{&inc}, 2))
	fmt.Println(through[int](shadow[int]{inc}, 2))
	fmt.Println(wrap(func(n int) int { return n * 3 }).Run(2), wrap(func(s string) string { return "<" + s + ">" }).Run("w"))

	var al alter[int] = second[string, int]{inc, "k"}
	var ap alter[int] = secondPlain[string, int]{plain[int]{5}, "k"}
	fmt.Println(al.Alt(1), ap.Alt(1))

	h := &holder[int]{inc}
	var s setter[int] = h
	s.Set(func(n int) int { return n * 10 })
	fmt.Println(s.Run(4), h.Run(5))

	var v any = holder[string]{dup}
	r, ok := v.(runner[string])
	_, no := v.(runner[int])
	fmt.Println(ok, no, r.Run("z"))
	fmt.Printf("%T\n", v)
}
