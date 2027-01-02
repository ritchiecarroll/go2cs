package main

import (
	"fmt"
	"strings"
	"unsafe"
)

// The targets of an assignment are evaluated from left to right, also where a later one holds an array.

type cell struct {
	n int
	a [2]int
}

var trace []string

func mark[T any](name string, x T) T {
	trace = append(trace, name)
	return x
}

func show(name string, values ...any) {
	fmt.Println(name, strings.Join(trace, " "), values)
	trace = nil
}

func two[A, B any](a A, b B) (A, B) {
	trace = append(trace, "two")
	return a, b
}

type places[T any] struct {
	s []T
	m map[int]T
	p *struct{ v T }
	q *[2]T
}

func newPlaces[T any]() places[T] {
	var zero T
	return places[T]{make([]T, 2), map[int]T{}, &struct{ v T }{zero}, new([2]T)}
}

func (p places[T]) show(name string, x int) { show(name, x, p.s, p.m, *p.p, *p.q) }

func arrays() {
	n, x := make([]int, 2), newPlaces[[2]int]()
	a, b := [2]int{1, 2}, [2]int{3, 4}

	mark("n", n)[mark("i", 1)], mark("s", x.s)[mark("j", 1)] = mark("v", 5), mark("w", a)
	x.show("element", n[1])
	mark("n", n)[mark("i", 0)], mark("p", x.p).v = mark("v", 6), mark("w", a)
	x.show("field", n[0])
	mark("n", n)[mark("i", 1)], *mark("q", &x.s[0]) = mark("v", 7), mark("w", b)
	x.show("pointer", n[1])
	mark("n", n)[mark("i", 1)], mark("q", x.q)[mark("j", 1)] = mark("v", 8), mark("w", b)
	x.show("array element", n[1])
	mark("n", n)[mark("i", 1)], mark("m", x.m)[mark("j", 1)] = mark("v", 9), mark("w", b)
	x.show("map element", n[1])

	mark("s", x.s)[mark("j", 1)], mark("n", n)[mark("i", 1)] = mark("w", b), mark("v", 10)
	x.show("array first", n[1])

	mark("n", n)[mark("i", 1)], mark("s", x.s)[mark("j", 1)] = two(11, a)
	x.show("two results", n[1])
	mark("n", n)[mark("i", 1)], mark("s", x.s)[mark("j", 0)] = mark("v", 12), b
	x.show("a value with no call", n[1])

	for mark("n", n)[mark("i", 1)], mark("s", x.s)[mark("j", 1)] = range [][2]int{a, b} {
	}
	x.show("range", n[1])
	for mark("n", n)[mark("i", 0)], mark("p", x.p).v = range map[int][2]int{7: a} {
	}
	x.show("range over a map", n[0])

	i := 0
	next := func(name string) int { trace = append(trace, name); i++; return i - 1 }
	n[next("i")], x.s[next("j")] = 13, a
	x.show("one counter", n[0])
}

func generic[T any](name string, a, b T) {
	n, x := make([]int, 2), newPlaces[T]()

	mark("n", n)[mark("i", 1)], mark("s", x.s)[mark("j", 1)] = mark("v", 5), mark("w", a)
	mark("n", n)[mark("i", 0)], mark("p", x.p).v = two(6, b)
	x.show(name, n[0])

	for mark("n", n)[mark("i", 1)], mark("q", x.q)[mark("j", 1)] = range []T{a, b} {
	}
	x.show(name+" in a range", n[1])
}

// Three targets, the array in the middle, at the end, and twice; a target inside another; a map element between two arrays.
func several() {
	n, s := make([]int, 2), make([][2]int, 2)
	a, b := [2]int{1, 2}, [2]int{3, 4}

	mark("n", n)[mark("i", 0)], mark("s", s)[mark("j", 0)], mark("o", n)[mark("k", 1)] = 1, a, 2
	show("middle", n, s)
	mark("n", n)[mark("i", 0)], mark("o", n)[mark("k", 1)], mark("s", s)[mark("j", 0)] = 3, 4, b
	show("end", n, s)
	mark("s", s)[mark("j", 0)], mark("n", n)[mark("i", 0)], mark("t", s)[mark("k", 1)] = a, 5, b
	show("twice", n, s)
	mark("s", s)[mark("j", 0)], mark("n", n)[mark("i", 0)], mark("t", s)[mark("k", 0)][mark("l", 1)] = b, 6, 9
	show("inside", n, s)

	m := map[int]int{}
	mark("s", s)[mark("j", 0)], mark("m", m)[mark("i", 1)], mark("t", s)[mark("k", 1)] = a, 7, b
	show("a map element between", m, s)
}

// The word behind a pointer to an unsafe.Pointer, and a pointer to a header, are stored after the statement as well.
func words() {
	n, x := make([]int, 2), 5
	var u unsafe.Pointer
	p := (*unsafe.Pointer)(unsafe.Pointer(&u))
	mark("n", n)[mark("i", 1)], *mark("p", p) = mark("v", 1), mark("w", unsafe.Pointer(&x))
	show("word", n, *(*int)(u))
}
