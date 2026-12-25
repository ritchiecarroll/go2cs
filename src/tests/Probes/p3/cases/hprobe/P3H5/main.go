package main

// A header-shaped struct that is generic, and one reached through an interface method.

import (
	"fmt"
	"unsafe"
)

type gh[T any] struct {
	p unsafe.Pointer
	n int
}

func (g *gh[T]) set(n int) { g.n = n }

func (g *gh[T]) bump() *gh[T] { g.n++; return g }

func setG[T any](g *gh[T], n int) { g.n = n; g.n++ }

func wholeG[T any](g *gh[T], o gh[T]) { *g = o }

type setter interface{ set(n int) }

type pair[T any] struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}

func viewOf[T any](b *[]T) *pair[T] { return (*pair[T])(unsafe.Pointer(b)) }

func trim[T any](b *[]T, n int) { viewOf(b).Len = n }

func trimParam[T any](h *pair[T], n int) { h.Len = n }

func main() {
	g := &gh[int]{}
	g.n = 2
	g.n += 3
	fmt.Println("generic local", g.n)
	g.set(7)
	m := g.n
	bumped := g.bump().n
	fmt.Println("generic method", m, bumped)
	setG(g, 9)
	fmt.Println("generic parameter", g.n)
	wholeG(g, gh[int]{n: 4})
	fmt.Println("generic whole", g.n)
	var s setter = g
	s.set(11)
	fmt.Println("generic interface", g.n)
	var v gh[string]
	(&v).n = 5
	setG(&v, 6)
	fmt.Println("generic value", v.n)

	b := []int{1, 2, 3, 4}
	trim(&b, 2)
	fmt.Println("generic view", b)
	c := []string{"a", "b", "c"}
	trimParam(viewOf(&c), 1)
	fmt.Println("generic view parameter", c)
	d := []byte("abcd")
	h := viewOf(&d)
	h.Len--
	*h = pair[byte]{h.Data, 2, 2}
	fmt.Println("generic view whole", string(d))
}
