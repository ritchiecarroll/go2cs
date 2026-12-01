package main

import "fmt"

// a: make([]T, n) in a generic function and in a method of a generic type; the elements are zeros
func fill[T any](n int) []T { return make([]T, n) }

type Ring[T any] struct{ buf []T }

func NewRing[T any](n int) *Ring[T] { return &Ring[T]{buf: make([]T, n)} }

func (r *Ring[T]) At(i int) T { return r.buf[i] }

func (r *Ring[T]) Grow(n int) { r.buf = append(r.buf, make([]T, n)...) }

// b: an array of T, a map of T made and missed with a blank ok, clear on a slice of T
func pair[T any]() [2]T {
	var a [2]T
	return a
}

func cleared[T any](s []T) []T {
	clear(s)
	return s
}

// c: a blank named result
func blank[T any]() (_ T, n int) { n = 1; return }

func (r *Ring[T]) Blank() (_ T, n int) { n = len(r.buf); return }

// d: non-generic controls
func plainBlank() (_ [2]int, n int) { n = 1; return }

type S struct{ a [2]int }

func plainStruct() (_ S, err error) { return }

func main() {
	fmt.Println(fill[[2]int](2), len(fill[[2]int](1)[0]))
	r := NewRing[[2]int](2)
	fmt.Println(r.At(1), len(r.At(0)))
	r.Grow(1)
	fmt.Println(r.buf)
	fmt.Println(pair[[2]int]())
	fmt.Println(cleared([][2]int{{1, 2}, {3, 4}}))
	fmt.Println(blank[[2]int]())
	fmt.Println(plainBlank())
	fmt.Println(plainStruct())
	fmt.Println(r.Blank())
}
