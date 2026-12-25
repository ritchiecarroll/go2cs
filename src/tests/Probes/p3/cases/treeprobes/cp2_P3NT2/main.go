package main

import "fmt"

type node struct{ v int }

func (n *node) Set(v int) { n.v = v }

type Setter[T any] interface {
	*T
	comparable
	Set(int)
}

func apply[T any, P Setter[T]](p P, v int) { p.Set(v) }

type SetAny[T any] interface {
	*T
	any
	Set(int)
}

func applyAny[T any, P SetAny[T]](p P, v int) { p.Set(v) }

type SetOnly[T any] interface {
	*T
	Set(int)
}

func applyOnly[T any, P SetOnly[T]](p P, v int) { p.Set(v) }

func main() {
	n := &node{}
	apply(n, 1)
	fmt.Println(n.v)
	applyAny(n, 2)
	fmt.Println(n.v)
	applyOnly(n, 3)
	fmt.Println(n.v)
}
