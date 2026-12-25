package main

import (
	"errors"
	"fmt"
)

type Box[T any] struct{ V T }

var base = errors.New("base")

func same[T any](v T) T { return v }

func try(n string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(n, "panic", e)
		}
	}()
	f()
}

func a[T any](v T, mut func(*T)) {
	c := make(chan T, 2)
	c <- v
	x := <-c
	mut(&x)
	fmt.Println("a", any(x), any(v))
}
func b[T any](v T, mut func(*T)) {
	var s [2]T
	c := make(chan T, 2)
	c <- v
	s[0] = <-c
	for i := range s {
		mut(&s[i])
	}
	fmt.Println("b", s[0], s[1])
}
func c[T any](v T) { m := map[string]T{"a": v}; t := m["a"]; fmt.Println("c", any(t), any(m["b"])) }
func d[T any](v T) { t := Box[T]{V: v}.V; fmt.Println("d", any(t)) }
func e[T any](v T) { s := []T{same(v), same(v)}; fmt.Println("e", len(s), any(s[0]), any(s[1])) }
func f[T any](v T, w T) { t := []T{v, w}; fmt.Println("f", len(t), any(t[1])) }
func g[T any](v T, mut func(*T)) {
	var s [2]T
	for i := range s {
		mut(&s[i])
	}
	p := &s[1]
	mut(p)
	fmt.Println("g", *p, s[0])
}

func main() {
	m := func(p *error) { *p = base }
	try("a", func() { a[error](nil, m) })
	try("b", func() { b[error](nil, m) })
	try("c", func() { c[error](nil) })
	try("d", func() { d[error](nil) })
	try("e", func() { e[error](nil) })
	try("f", func() { f[error](nil, base) })
	try("g", func() { g[error](nil, m) })
	try("a2", func() { a[any](nil, func(p *any) { *p = 1 }) })
	try("e2", func() { e[any](nil) })
	try("b3", func() { b[fmt.Stringer](nil, func(p *fmt.Stringer) {}) })
}
