package main

import "fmt"

// Pipe is a GENERIC func type; a generic struct that embeds it implements a generic interface through its methods.
type Pipe[T any] func(T) T

func (p Pipe[T]) Run(v T) T { return p(p(v)) }

func (p *Pipe[T]) Set(f func(T) T) { *p = f }

// Once names the type parameter its own way.
func (p Pipe[E]) Once(v E) (once E) { return p(v) }

type runner[T any] interface{ Run(T) T }

type setter[T any] interface {
	runner[T]
	Set(func(T) T)
}

type oncer[T any] interface{ Once(T) T }

type holder[T any] struct{ Pipe[T] }

// deep has Run from a struct that has it from the func type.
type deep[T any] struct {
	holder[T]
	n int
}

// keyed gives the func type its second parameter.
type keyed[K comparable, V any] struct {
	Pipe[V]
	key K
}

type byPointer[T any] struct{ *Pipe[T] }

// cell and pair are generic structs whose methods name the type parameters their own way, pair's in the other order.
type cell[T any] struct{ v T }

func (c cell[E]) Once(v E) E { return c.v }

func (c *cell[E]) Put(v E) *E {
	c.v = v
	return &c.v
}

type pair[K comparable, V any] struct {
	key K
	val V
}

func (p pair[V, K]) Flip() (K, V) { return p.val, p.key }

type putter[T any] interface {
	oncer[T]
	Put(T) *T
}

type flipper[A, B any] interface{ Flip() (A, B) }

type cellHolder[K comparable, V any] struct {
	cell[V]
	key K
}

type cellPointer[T any] struct{ *cell[T] }

type pairHolder[X any, Y comparable] struct{ pair[Y, X] }

func through[T any](r runner[T], v T) T { return r.Run(v) }

func wrap[T any](f func(T) T) runner[T] { return holder[T]{f} }

func generics() {
	inc := Pipe[int](func(n int) int { return n + 1 })
	dup := Pipe[string](func(s string) string { return s + s })

	fmt.Println(through[int](holder[int]{inc}, 7), through[string](holder[string]{dup}, "a"))
	fmt.Println(through[int](deep[int]{holder[int]{inc}, 1}, 7), through[int](&deep[int]{holder[int]{inc}, 1}, 8))
	fmt.Println(through[int](keyed[string, int]{inc, "k"}, 1), through[string](keyed[string, string]{dup, "k"}, "b"))
	fmt.Println(through[int](byPointer[int]{&inc}, 2))
	fmt.Println(wrap(func(n int) int { return n * 3 }).Run(2), wrap(func(s string) string { return "<" + s + ">" }).Run("w"))

	var o oncer[string] = &keyed[int, string]{dup, 1}
	fmt.Println(o.Once("c"), keyed[string, int]{inc, "k"}.Once(1))

	h := &holder[int]{inc}
	var s setter[int] = h
	s.Set(func(n int) int { return n * 10 })
	fmt.Println(s.Run(4), h.Run(5))

	var v any = holder[string]{dup}
	r, ok := v.(runner[string])
	_, no := v.(runner[int])
	fmt.Println(ok, no, r.Run("z"))

	ch := &cellHolder[string, int]{cell[int]{5}, "k"}
	var p putter[int] = ch
	*p.Put(6)++
	fmt.Println(p.Once(1), ch.v, oncer[int](*ch).Once(0))

	var q putter[string] = cellPointer[string]{&cell[string]{"x"}}
	*q.Put("y") += "z"
	fmt.Println(q.Once(""))

	var f flipper[int, string] = pairHolder[int, string]{pair[string, int]{"n", 2}}
	fmt.Println(f.Flip())
}
